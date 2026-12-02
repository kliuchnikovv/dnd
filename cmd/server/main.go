// Команда server — тонкий транспорт над доменом: HTTP для health и старта
// сессии, WebSocket для реального времени (следующие фазы). Игровой логики
// здесь нет — состояние живёт в ядре.
//
// Конфигурация из окружения (Railway): PORT — порт (по умолчанию 8080),
// CASES_DIR — корень дел (по умолчанию "cases").
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// Регистрирует архетип "deduction" в реестре сценариев (см. core/scenario.go).
	_ "github.com/kliuchnikovv/dnd/core/scenarios/deduction"
	// Регистрирует системы правил в реестре (см. core/ruleset.go).
	_ "github.com/kliuchnikovv/dnd/rules/dnd5e"
	_ "github.com/kliuchnikovv/dnd/rules/threshold"
	// Регистрирует view-меры dnd5e в реестре view-правил (ADR-0010,
	// спека 2). Импорт разведён с механикой (rules/dnd5e), чтобы ядро и
	// сценарий-приключение не тянули view в свой транзитивный граф.
	_ "github.com/kliuchnikovv/dnd/rules/cyberpunk"
	_ "github.com/kliuchnikovv/dnd/rules/dnd5e/view5e"
	"github.com/kliuchnikovv/dnd/server"
)

func main() {
	addr := ":" + env("PORT", "8080")
	casesDir := env("CASES_DIR", "cases")

	// Журнал: Postgres, если задан DATABASE_URL (прод/Railway), иначе память
	// (локальный прогон без БД). Реплей и восстановление сессии одинаковы для
	// обоих — разнится только долговечность. buildManager также возвращает
	// стор персонажей (pg или in-memory) привязанный к тому же пулу.
	built := buildManager(casesDir)
	defer built.close()

	authCtx, cancelAuth := context.WithTimeout(context.Background(), 30*time.Second)
	svc, devAuth := buildAuth(authCtx, built.mgr)
	cancelAuth()

	// Каталог дел — витрина для GET /cases. Ошибка здесь про дело, которое не
	// проходит собственную валидацию: останавливаем старт, а не отдаём
	// недогруженный каталог.
	catalog, err := server.LoadCatalog(casesDir)
	if err != nil {
		log.Fatalf("case catalogue: %v", err)
	}

	srv := server.New(built.mgr, server.WithAuth(svc, devAuth), server.WithCatalog(catalog), server.WithCharacters(built.characters))
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Останов по сигналу: перестаём принимать новое и даём текущему
	// дозавершиться. В следующих фазах сюда добавится закрытие сокетов и
	// дослив буферов прозы.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go func() {
		log.Printf("server listens on %s (cases: %s)", addr, casesDir)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("received the stop signal, shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown: %v", err)
	}
	log.Printf("stopped cleanly")
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// buildResult — то что buildManager возвращает: менеджер, стор персонажей
// и функция закрытия ресурсов.
type buildResult struct {
	mgr        *server.Manager
	characters server.CharacterStore
	close      func()
}

// buildManager выбирает журнал по окружению. С DATABASE_URL — Postgres: копит
// миграции, прогревает кэш живыми сессиями (клиент после рестарта не ждёт
// ленивого восстановления). Без него — журнал в памяти. Возвращает менеджер,
// стор персонажей и функцию закрытия ресурсов для graceful shutdown.
func buildManager(casesDir string) buildResult {
	narrator, parser, vjudge, sceneGen, err := buildNarrator()
	if err != nil {
		log.Fatalf("prose: %v", err)
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Printf("journal: in memory (DATABASE_URL is not set)")
		mgr := server.NewManager(casesDir).WithNarrator(narrator).WithInterpreter(parser).
			WithVignetteJudge(vjudge).WithSceneGenerator(sceneGen).
			WithWorldLayer()
		return buildResult{mgr: mgr, characters: server.NewCharacterStore(), close: func() {}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	st, err := server.NewPgStore(ctx, dsn)
	if err != nil {
		log.Fatalf("journal: Postgres: %v", err)
	}
	mgr := server.NewManagerWithStore(casesDir, st).WithNarrator(narrator).WithInterpreter(parser).
		WithVignetteJudge(vjudge).WithSceneGenerator(sceneGen).
		WithWorldLayer()
	if err := mgr.WarmCache(ctx); err != nil {
		log.Fatalf("warming the session cache: %v", err)
	}
	characters, err := server.NewPgCharacterStoreFromStore(ctx, dsn)
	if err != nil {
		log.Fatalf("character store: %v", err)
	}
	log.Printf("journal: Postgres")
	return buildResult{mgr: mgr, characters: characters, close: func() { _ = st.Close(context.Background()) }}
}
