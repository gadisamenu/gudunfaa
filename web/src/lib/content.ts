// Long-form page text. Kept apart from i18n.ts because it is prose, not UI
// labels. The Afaan Oromoo text is a first draft for speakers to review.
import type { Lang } from '#lib/i18n.ts';

export interface Section {
	id: string;
	title: string;
	body: string[];
	list?: string[];
}

export interface Doc {
	title: string;
	lead: string;
	sections: Section[];
}

const about: Record<Lang, Doc> = {
	en: {
		title: 'About the archive',
		lead: 'A community-led home for Oromo language and culture, starting with a dictionary built by the people who speak it.',
		sections: [
			{
				id: 'why',
				title: 'Why this archive exists',
				body: [
					'Afaan Oromoo is spoken by tens of millions of people across many regions and in a growing diaspora. Much of its richness lives in everyday speech, in elders’ memory and in regional words that rarely reach a book.',
					'This archive gives that knowledge a lasting, shared home: searchable, carefully credited, and shaped by the communities it comes from.'
				]
			},
			{
				id: 'dictionary',
				title: 'The dictionary',
				body: [
					'Every entry is written in Qubee and can hold several meanings, example sentences and other forms of the word. Where a meaning or form belongs to a region, it is tagged with that region so that varieties sit side by side rather than one being treated as correct.',
					'Search is forgiving: you can leave out doubled letters and the apostrophe, and still find the word.'
				]
			},
			{
				id: 'how',
				title: 'How contributions work',
				body: ['Anyone with an account can contribute. Each contribution goes through community review before it is published.'],
				list: [
					'You add a word, a correction, or knowledge on behalf of an elder with their consent.',
					'A community reviewer checks it, may ask for changes, and sees possible duplicates.',
					'Once approved, it is published with the credit you chose, under the licence you chose.',
					'You can change who can see it, or ask for it to be removed, at any time.'
				]
			},
			{
				id: 'humble',
				title: 'A humble record',
				body: [
					'This archive grows with its communities. It does not define Oromo culture; it gathers many voices. If something here is wrong, incomplete or should not be public, please tell us through the entry page.'
				]
			},
			{
				id: 'next',
				title: 'What comes next',
				body: [
					'Proverbs and sayings now sit alongside the dictionary: each one has its meaning and when it is used, and its words link to their dictionary entries. Next come riddles, folktales and audio recordings, built on the same consent and review process.'
				]
			}
		]
	},
	om: {
		title: "Waa'ee kuusaa kanaa",
		lead: "Mana hawaasni durfu kan afaanii fi aadaa Oromoo; galmee jechootaa warra afaanicha dubbatuun ijaarameen jalqaba.",
		sections: [
			{
				id: 'why',
				title: 'Maaliif kuusaan kun jira',
				body: [
					"Afaan Oromoo naannolee hedduu fi biyya alaa keessatti namoota miliyoona kurnoota hedduun dubbatama. Badhaadhinni isaa baay'een dubbii guyyaa guyyaa, yaadannoo maanguddootaa fi jechoota naannoo kitaaba keessa hin galin keessa jira.",
					"Kuusaan kun beekumsa sana mana turaa fi waloo kenna: kan barbaadamu, of eeggannoon kan ibsamu, fi hawaasa irraa dhufeen kan bocamu."
				]
			},
			{
				id: 'dictionary',
				title: 'Galmee jechootaa',
				body: [
					"Galmeen hundi Qubeen barreeffama, hiikkaa hedduu, fakkeenyaa fi unka biroo qabaachuu danda'a. Hiikkaan ykn unki naannoo tokkoof yoo ta'e, naannoo sanaan mallatteeffama; kanaaf unkaaleen wal cinaa taa'u, tokko qofti sirrii jedhamee hin ilaalamu.",
					"Barbaachi salphaa dha: qubee dachaa fi hudhaa dhiiftee illee jecha ni argatta."
				]
			},
			{
				id: 'how',
				title: 'Gumaachi akkamitti hojjeta',
				body: ["Namni herrega qabu kamiyyuu gumaachuu ni danda'a. Gumaachi hundi osoo hin maxxanfamin dura hawaasaan sakatta'ama."],
				list: [
					"Jecha, sirreeffama ykn beekumsa maanguddoo hayyama isaanii waliin galchita.",
					"Sakatta'aan hawaasaa ni ilaala, sirreeffama gaafachuu danda'a, jechoota walfakkaatanis ni arga.",
					"Erga fudhatamee booda, maqaa fi hayyama ati filatteen ni maxxanfama.",
					"Yeroo kamiyyuu eenyu akka argu jijjiiruu ykn akka haqamu gaafachuu ni dandeessa."
				]
			},
			{
				id: 'humble',
				title: 'Galmee gad of qabu',
				body: [
					"Kuusaan kun hawaasa waliin guddata. Aadaa Oromoo guutummaatti hin ibsu; sagalee hawaasaa hedduu walitti qaba. Wanti asitti argamu dogoggora, kan hin guutamne ykn ifatti ba'uu kan hin qabne yoo ta'e, fuula galmee sanaa irraa nutti himi."
				]
			},
			{
				id: 'next',
				title: 'Kan itti aanu',
				body: [
					"Mammaaksonnii fi jechamni amma galmee jechootaa cinaa jiru: tokkoon tokkoon isaanii hiikkaa fi yeroo itti fayyadaman qaba, jechoonni isaanii galmee jechootaatti walitti hidhamu. Itti aansuun hiibboo, durdurii fi sagaleen waraabame ni dhufu; hundi adeemsa hayyamaa fi sakatta'iinsaa tokkoon ijaaramu."
				]
			}
		]
	}
};

const policy: Record<Lang, Doc> = {
	en: {
		title: 'Consent & stewardship',
		lead: 'How the archive treats what you share: who can see it, how you are credited, and how it can be removed.',
		sections: [
			{
				id: 'sharing',
				title: 'Who can see a contribution',
				body: ['When you contribute, you choose one of three levels. Material whose sharing level is not recorded is not accepted.'],
				list: [
					'Everyone: shown on the public site.',
					'Community: visible only to signed-in community members. It is never cached publicly or sent to public search.',
					'Reviewers only: kept safely for the record and never displayed. Use this for sensitive or sacred knowledge.'
				]
			},
			{
				id: 'changes',
				title: 'Changing who can see it',
				body: [
					'Anyone credited on an entry can make it more restricted at any time. Only the original contributor can open it to more people. A reviewer can make an item more restricted, never less, without the contributor’s agreement. Changes made by administrators are logged.'
				]
			},
			{
				id: 'credit',
				title: 'Credit',
				body: [
					'You choose how you are credited: with your account name, another name you choose, or anonymously. If you record knowledge on behalf of someone else, such as an elder, you record their name (or that they wish to stay anonymous), your relationship to them, how they gave consent (spoken, written or recorded) and when. Their choices apply, not yours.'
				]
			},
			{
				id: 'review',
				title: 'Review',
				body: [
					'Every contribution is checked by a community reviewer before it is published. Reviewers cannot approve their own contributions. Where regions disagree on a meaning, both are kept as separate meanings tagged by region.'
				]
			},
			{
				id: 'removal',
				title: 'Removal',
				body: ['You need an account to request removal, so that requests can be followed up.'],
				list: [
					'If you contributed the item, your request hides it immediately.',
					'The knowledge holder, their family or a community reviewer can also ask. A reviewer decides within 7 days, and if the request is about consent or sensitive knowledge, the item is hidden while it is decided.',
					'Hidden items are permanently deleted, with their media, after 30 days unless they are restored. The removal log keeps only the action, not the content.'
				]
			},
			{
				id: 'licence',
				title: 'Licence',
				body: [
					'Public items are shared under Creative Commons BY-NC-SA 4.0 by default: others may share and adapt them with credit, not for commercial use, and under the same terms. You may instead choose “all rights reserved, shared with permission”.'
				]
			},
			{
				id: 'stewardship',
				title: 'Stewardship',
				body: [
					'Until a community body is formed, the project maintainer looks after the archive and its backups. The aim is to hand stewardship to the community as it grows. The site’s code is open source under the AGPL-3.0 licence.'
				]
			}
		]
	},
	om: {
		title: 'Hayyamaa fi eegumsa',
		lead: "Kuusaan wanta ati qooddu akkamitti akka qabu: eenyu akka argu, maqaan kee akkamitti akka ibsamu, fi akkamitti akka haqamu.",
		sections: [
			{
				id: 'sharing',
				title: 'Gumaacha eenyutu arga',
				body: ["Yeroo gumaachitu sadarkaa sadan keessaa tokko filatta. Wanti sadarkaan qoodinsaa isaa hin galmoofne hin fudhatamu."],
				list: [
					"Nama hundaaf: marsariitii irratti ifatti ni mul'ata.",
					"Hawaasaaf: miseensota seenan qofatu arga. Gonkumaa ifatti hin kuufamu, barbaacha ifaatiifis hin ergamu.",
					"Sakatta'oota qofaaf: galmeef eegama, gonkumaa hin agarsiifamu. Beekumsa iccitii ykn qulqulluuf kana fayyadami."
				]
			},
			{
				id: 'changes',
				title: 'Eenyu akka argu jijjiiruu',
				body: [
					"Namni galmee irratti maqaan isaa ibsame kamiyyuu yeroo kamiyyuu daangessuu ni danda'a. Kan jalqaba gumaache qofatu nama dabalataaf banuu danda'a. Sakatta'aan hayyama gumaachaa malee daangessuu malee banuu hin danda'u. Jijjiiramni bulchitootaan godhamu ni galmaa'a."
				]
			},
			{
				id: 'credit',
				title: 'Maqaa ibsuu',
				body: [
					"Akkamitti akka maqaan kee ibsamu ati filatta: maqaa herrega keetiin, maqaa biraa filatteen, ykn maqaa malee. Nama biraa (fkn. maanguddoo) bakka bu'uun yoo galchite, maqaa isaanii (ykn maqaa malee akka ta'u), firummaa keessan, akkaataa hayyama itti kennan (afaaniin, barreeffamaan ykn sagaleen) fi guyyaa ni galmeessita. Filannoon isaanii hojiirra oola, kan kee miti."
				]
			},
			{
				id: 'review',
				title: "Sakatta'iinsa",
				body: [
					"Gumaachi hundi osoo hin maxxanfamin dura sakatta'aa hawaasaatiin ni ilaalama. Sakatta'oonni gumaacha ofii isaanii fudhachuu hin danda'an. Naannoleen hiikkaa irratti yoo wal hin simne, lachuu hiikkaa adda addaa ta'anii naannoon mallatteeffamu."
				]
			},
			{
				id: 'removal',
				title: 'Haquu',
				body: ["Gaaffiin akka hordofamuuf, haqamuu gaafachuuf herrega barbaachisa."],
				list: [
					"Yoo ati kana gumaachite, gaaffiin kee battaluma dhoksa.",
					"Abbaan beekumsaa, maatiin isaanii ykn sakatta'aan hawaasaa gaafachuu ni danda'u. Sakatta'aan guyyaa 7 keessatti murteessa; gaaffiin hayyama ykn beekumsa iccitii yoo ta'e, hanga murtiin kennamutti dhokfama.",
					"Wantoonni dhokfaman yoo hin deebi'in guyyaa 30 booda miidiyaa isaanii waliin guutummaatti haqamu. Galmeen haqamuu gocha qofa qaba, qabiyyee miti."
				]
			},
			{
				id: 'licence',
				title: 'Hayyama',
				body: [
					"Wantoonni ifatti mul'atan durtiidhaan Creative Commons BY-NC-SA 4.0 jalatti qoodamu: namoonni biroo maqaa ibsanii, daldalaaf osoo hin taane, haala walfakkaatuun qooduu fi fooyyessuu ni danda'u. Bakka kanaa 'mirgi hundi eegamaa, hayyamaan qoodame' filachuu ni dandeessa."
				]
			},
			{
				id: 'stewardship',
				title: 'Eegumsa',
				body: [
					"Hanga qaamni hawaasaa hundeeffamutti, qindeessaan pirojektichaa kuusaa fi kuusaa isaa isa lammataa ni eega. Kaayyoon, akkuma hawaasni guddatuun eegumsa hawaasatti dabarsuu dha. Koodiin marsariitii kanaa hayyama AGPL-3.0 jalatti banaa dha."
				]
			}
		]
	}
};

export const docs = { about, policy };
