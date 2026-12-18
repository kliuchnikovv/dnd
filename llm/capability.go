package llm

// Registry of role permissions. ADR-0001: LLMs propose, the core disposes — and
// each role has its own permissions. This used to live in a single boolean
// function over a list of roles plus a verbal agreement on who reads what; as
// the number of roles grew, the agreement turned into a hole — a new role
// quietly gained extra reads or extra rights.
//
// The registry is the single truth about permissions. RequiresStrictOutput is
// derived from it, the router filters by it, the tests enforce it.

// ReadScope — the domain of reading. The set is closed deliberately: what is
// not in a role's scope does not reach its prompt.
//
// There is NO scope here for the case truth and other gated facts, and none
// should ever appear. The cases.truth type is already unserialisable — the
// absence of a constant makes that the rule for every role, not a property of
// one type.
type ReadScope string

const (
	// ReadScenePublic — what is visible around: place, people present, setting.
	ReadScenePublic ReadScope = "scene_public"
	// ReadPartyKnowledge — case facts the party already knows.
	ReadPartyKnowledge ReadScope = "party_knowledge"
	// ReadCarriedItems — what the party carries.
	ReadCarriedItems ReadScope = "carried_items"
	// ReadOwnDossier — the character's dossier: voice, wants, threads.
	ReadOwnDossier ReadScope = "own_dossier"
	// ReadMasterGrants — what the Master granted the character in response to needs.
	ReadMasterGrants ReadScope = "master_grants"
	// ReadWorldCanon — what is already decided about the world.
	ReadWorldCanon ReadScope = "world_canon"
	// ReadAuthoredFlavour — authored case text: the frame that holds the speech.
	ReadAuthoredFlavour ReadScope = "authored_flavour"
	// ReadMechanicalOutcome — the turn outcome from the core: fact key, price.
	ReadMechanicalOutcome ReadScope = "mechanical_outcome"
	// ReadCandidateLine — the line put up for checking.
	ReadCandidateLine ReadScope = "candidate_line"
	// ReadPlayerInput — the player's phrase.
	ReadPlayerInput ReadScope = "player_input"
)

// ProposalKind — what a role may PROPOSE to the core. Not to apply: the core
// applies, after validating. "Proposes nothing" is an empty Proposes, not a
// separate constant: two ways of saying one thing would drift apart.
type ProposalKind string

const (
	// ProposeCommand — the player's action, parsed out of their phrase.
	ProposeCommand ProposalKind = "command"
	// ProposeCanonAmbient — extending the world with a detail on request.
	ProposeCanonAmbient ProposalKind = "canon_ambient"
	// ProposeWorldMutation — a change to world state.
	ProposeWorldMutation ProposalKind = "world_mutation"
	// ProposePlaceKnown — telling the player about the place the road leads to.
	// Not a decision about the world: the place is already in the case, the
	// character merely says that it exists and where.
	ProposePlaceKnown ProposalKind = "place_known"
)

// Capability — the permissions of one role: what it reads and what it proposes.
//
// There is no direct-mutation field here, and that is constructive rather than
// an oversight: ADR-0001 leaves LLMs no right to change state, and a right
// that has nowhere to be written cannot be granted by mistake.
type Capability struct {
	Reads    []ReadScope
	Proposes []ProposalKind
}

// Capabilities — permissions by role.
var Capabilities = map[Role]Capability{
	RoleIntentParser: {
		Reads:    []ReadScope{ReadPlayerInput, ReadScenePublic, ReadPartyKnowledge, ReadCarriedItems},
		Proposes: []ProposalKind{ProposeCommand},
	},
	// RoleChatMaster parses the phrase and answers in the Master's voice in
	// one call: the parser's scope gains the authored frame that holds this
	// speech. It proposes the same thing the parser does — the command.
	RoleChatMaster: {
		Reads: []ReadScope{
			ReadPlayerInput, ReadScenePublic, ReadPartyKnowledge,
			ReadCarriedItems, ReadAuthoredFlavour,
		},
		Proposes: []ProposalKind{ProposeCommand},
	},
	RoleNarrator: {
		Reads: []ReadScope{
			ReadAuthoredFlavour, ReadScenePublic, ReadWorldCanon, ReadMechanicalOutcome, ReadPlayerInput,
		},
		Proposes: []ProposalKind{ProposeCanonAmbient},
	},
	// The actor proposes exactly one thing: the place they talked about. Case
	// facts and decisions about the world they still do not propose — what they
	// do not know, they ask the Master about. The view is narrow, and a place
	// cannot be invented: the set of nodes is closed by the case.
	//
	// World canon and the authored frame (the setting bible) are in the scope
	// deliberately: without them the character invents what has already been
	// decided — and that is exactly what the guard catches. There is no leak
	// here: both are public world material.
	RoleActor: {
		Reads: []ReadScope{
			ReadPlayerInput, ReadPartyKnowledge, ReadOwnDossier,
			ReadMasterGrants, ReadScenePublic, ReadWorldCanon, ReadAuthoredFlavour,
		},
		Proposes: []ProposalKind{ProposePlaceKnown},
	},
	// Judges return a verdict as advice, not a proposal: their output does not
	// reach state, and a bad parse costs a pale remark, not canon. The guard
	// sees exactly what the actor sees, plus the line being checked: it judges
	// whether the character went outside their material, and the material is
	// obliged to be the very same. A narrower scope for a judge would mean it
	// cuts what is legitimate.
	RoleCanonGuard: {
		Reads: []ReadScope{
			ReadCandidateLine, ReadPlayerInput, ReadPartyKnowledge, ReadOwnDossier,
			ReadMasterGrants, ReadScenePublic, ReadWorldCanon, ReadAuthoredFlavour,
		},
	},
	RoleModeration: {
		Reads: []ReadScope{ReadPlayerInput, ReadCandidateLine},
	},
	// RoleOptions gives the words of an option set the shape of a line. It
	// proposes NOTHING, and that is load-bearing: its output does not reach
	// state, so it needs no strict provider, and a bad parse costs a pale
	// line, not canon.
	//
	// The scope is exactly what the option set is built from. It does not need
	// to be wider: only what the code has already chosen can be named in words.
	RoleOptions: {
		Reads: []ReadScope{ReadScenePublic, ReadPartyKnowledge, ReadCarriedItems},
	},
	// RoleWorldsmith — the steward of the environment from ADR-0001: it
	// decides the non-canonical layer of the world and proposes it to the core.
	RoleWorldsmith: {
		Reads:    []ReadScope{ReadWorldCanon, ReadScenePublic},
		Proposes: []ProposalKind{ProposeCanonAmbient, ProposeWorldMutation},
	},
	// RoleRubricJudge — the Master's Reference Standard judge for the soft
	// items (eval/rubric). It proposes nothing to the core (it only judges
	// someone else's prose) and gets no case truth in its scope (D13 is held
	// by a structural check in AutoJudge over TurnRecord.SceneTruth — the
	// judge must not see it).
	RoleRubricJudge: {
		Reads: []ReadScope{
			ReadCandidateLine,     // the Master's prose being scored
			ReadPlayerInput,       // player's input (for A1, C8 — was it grounded)
			ReadScenePublic,       // neutral scene (context)
			ReadMechanicalOutcome, // roll/margin (for B5, B7, A2.b cross-check)
		},
	},
}
