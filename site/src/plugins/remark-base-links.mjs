// Prefixes root-relative Markdown links ("/guides/webhooks/") with the site's
// base path, so docs can link to each other without hard-coding where the
// site is hosted.
import { visit } from 'unist-util-visit';

export function remark_base_links({ base }) {
	const prefix = base.replace(/\/$/, '');
	return (tree) => {
		if (prefix === '') {
			return;
		}
		visit(tree, ['link', 'definition'], (node) => {
			const url = node.url;
			if (typeof url !== 'string') {
				return;
			}
			if (!url.startsWith('/') || url.startsWith('//')) {
				return;
			}
			if (url === prefix || url.startsWith(prefix + '/')) {
				return;
			}
			node.url = prefix + url;
		});
	};
}
