// Badge colour per submission or removal status.
const tone: Record<string, string> = {
	pending: 'badge-info',
	open: 'badge-info',
	changes_requested: 'badge-warn',
	hidden: 'badge-warn',
	approved: 'badge-ok',
	restored: 'badge-ok',
	rejected: 'badge-danger',
	purged: 'badge-danger'
};

export const statusClass = (status: string) => tone[status] ?? '';
