export type Role = 'contributor' | 'reviewer' | 'admin';

export interface User {
	id: string;
	email: string;
	display_name: string;
	role: Role;
}

export interface Region {
	id: string;
	name_om: string;
	name_en: string;
	kind: string;
}

export interface Example {
	text: string;
	translation?: string;
	region?: Region;
}

export interface Sense {
	definition: string;
	definition_lang: 'om' | 'en';
	region?: Region;
	usage_note?: string;
	examples: Example[];
}

export interface Variant {
	form: string;
	kind: 'regional' | 'dialect' | 'spelling' | 'script';
	region?: Region;
	note?: string;
}

export interface Entry {
	id: string;
	headword: string;
	part_of_speech?: string;
	sharing: 'public' | 'community' | 'restricted';
	status?: string;
	version?: number;
	senses: Sense[];
	variants: Variant[];
}

export interface Summary {
	id: string;
	headword: string;
	part_of_speech?: string;
	summary: string;
}

export type Sharing = Entry['sharing'];

export interface ExampleInput {
	text: string;
	translation?: string | null;
	region_id?: string | null;
}

export interface SenseInput {
	definition: string;
	definition_lang: 'om' | 'en';
	region_id?: string | null;
	usage_note?: string | null;
	examples: ExampleInput[];
}

export interface VariantInput {
	form: string;
	kind: Variant['kind'];
	region_id?: string | null;
	note?: string | null;
}

export interface EntryInput {
	headword: string;
	part_of_speech?: string | null;
	sharing: Sharing;
	senses: SenseInput[];
	variants: VariantInput[];
}

export interface Holder {
	name?: string;
	attribution: 'named' | 'anonymous';
	relationship: string;
	consent_method: 'spoken' | 'written' | 'recorded';
	consent_date: string;
}

export interface Attribution {
	mode: 'named' | 'chosen_name' | 'anonymous';
	name?: string;
}

export type SubmissionStatus = 'pending' | 'changes_requested' | 'approved' | 'rejected' | 'withdrawn';

export interface Duplicate {
	id: string;
	headword: string;
	score: number;
}

export type ItemType = 'entry' | 'proverb' | 'work';

export interface ProverbInput {
	text: string;
	meaning: string;
	meaning_lang: 'om' | 'en';
	literal?: string | null;
	usage?: string | null;
	region_id?: string | null;
	words: string[];
	sharing: Sharing;
}

export interface WordLink {
	word: string;
	entry_id: string;
	headword: string;
}

export interface Proverb {
	id: string;
	text: string;
	meaning: string;
	meaning_lang: 'om' | 'en';
	literal?: string;
	usage?: string;
	region?: Region;
	words: string[];
	links: WordLink[];
	sharing: Sharing;
	status?: string;
	version?: number;
}

export interface ProverbSummary {
	id: string;
	text: string;
	meaning: string;
}

export interface Submission {
	id: string;
	kind: 'new_entry' | 'change_entry' | 'new_proverb' | 'change_proverb' | 'new_work' | 'change_work';
	item_type: ItemType;
	title: string;
	target_id?: string;
	entry?: EntryInput;
	proverb?: ProverbInput;
	work?: WorkInput;
	media: string[];
	status: SubmissionStatus;
	attribution: Attribution;
	licence: string;
	holder?: Holder;
	note?: string;
	duplicate_of?: string;
	submitted_by: string;
	submitter_name: string;
	review_note?: string;
	result_id?: string;
	created_at: string;
	duplicates?: Duplicate[];
	current?: Entry;
	current_proverb?: Proverb;
	current_work?: Work;
}

export interface Credit {
	name: string | null;
	role: 'contributor' | 'knowledge_holder';
	mine?: boolean;
}

export interface Credits {
	credits: Credit[];
	licence: string;
	original?: boolean;
}

export interface Removal {
	id: string;
	item_type: ItemType;
	item_id: string;
	headword?: string;
	relation: string;
	reason: string;
	details?: string;
	status: string;
	item_hidden: boolean;
	decision_note?: string;
	created_at: string;
	purge_after?: string;
}

export type CollectionId = 'riddle' | 'folktale' | 'song' | 'history' | 'custom' | 'art' | 'food' | 'place';

export interface Location {
	lat: number;
	lon: number;
}

export interface WorkInput {
	collection: CollectionId;
	subtype?: string | null;
	title: string;
	summary?: string | null;
	body?: string | null;
	body_lang: 'om' | 'en';
	translation?: string | null;
	answer?: string | null;
	context?: string | null;
	region_id?: string | null;
	location?: Location | null;
	words: string[];
	sharing: Sharing;
}

export interface Work {
	id: string;
	collection: CollectionId;
	subtype?: string;
	title: string;
	summary?: string;
	body?: string;
	body_lang: 'om' | 'en';
	translation?: string;
	answer?: string;
	context?: string;
	region?: Region;
	location?: Location;
	words: string[];
	links: WordLink[];
	sharing: Sharing;
	status: string;
	version: number;
	published_at?: string;
	updated_at: string;
}

export interface WorkSummary {
	id: string;
	collection: CollectionId;
	subtype?: string;
	title: string;
	summary: string;
	region?: Region;
}

export interface Recording {
	id: string;
	status: 'processing' | 'ready' | 'failed';
	title?: string;
	speaker?: string;
	region?: Region;
	duration_ms?: number;
	bytes?: number;
	consent_method?: string;
	consent_date?: string;
	error?: string;
}

export interface Daily {
	day: string;
	entry?: Summary;
	proverb?: ProverbSummary;
	riddle?: WorkSummary;
}

export interface MapPoint {
	id: string;
	collection: CollectionId;
	title: string;
	location: Location;
	region?: Region;
}

export interface Version {
	version: number;
	created_at: string;
	by?: string;
}

export interface UsedIn {
	proverbs: ProverbSummary[];
	works: WorkSummary[];
}

export interface LearnPath {
	id: string;
	slug: string;
	title: string;
	summary: string;
	level: 'beginner' | 'intermediate' | 'advanced';
	status: 'draft' | 'published';
	position: number;
	steps: number;
	done: number;
	updated_at: string;
}

export interface LearnStep {
	id: string;
	position: number;
	item_type: ItemType;
	item_id: string;
	collection?: CollectionId;
	title: string;
	note?: string;
	done: boolean;
}

export interface LearnPathDetail extends LearnPath {
	items: LearnStep[];
}

export interface Report {
	id: string;
	item_type?: ItemType;
	item_id?: string;
	item_title?: string;
	item_collection?: CollectionId;
	item_status?: string;
	reported_user_id?: string;
	reported_user?: string;
	reason: string;
	details?: string;
	status: 'open' | 'resolved' | 'dismissed';
	resolution_note?: string;
	handled_at?: string;
	created_at: string;
}

export interface AuditEntry {
	id: string;
	actor_name: string;
	action: string;
	item_type?: string;
	item_id?: string;
	item_title?: string;
	item_collection?: CollectionId;
	detail: Record<string, unknown> | null;
	created_at: string;
}

export interface Account {
	id: string;
	email: string;
	display_name: string;
	role: Role;
	status: 'active' | 'blocked';
	created_at: string;
}

export interface Run {
	id: string;
	kind: 'backup' | 'export';
	scope?: 'full' | 'public';
	status: 'running' | 'done' | 'failed' | 'withdrawn';
	bytes?: number;
	counts: Record<string, number> | null;
	verified: boolean;
	error?: string;
	created_at: string;
	finished_at?: string;
}
