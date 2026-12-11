// Fails the build when a page links to a page or anchor that does not exist
// in the built site. Run after `astro build`: node scripts/check-links.mjs
import { readFileSync, readdirSync, statSync, existsSync } from 'node:fs';
import { join, relative } from 'node:path';

const dist = new URL('../dist/', import.meta.url).pathname;
const base = '/youre-missing-a-meeting';

function html_files(dir) {
	const out = [];
	for (const name of readdirSync(dir)) {
		const path = join(dir, name);
		if (statSync(path).isDirectory()) {
			out.push(...html_files(path));
		} else if (name.endsWith('.html')) {
			out.push(path);
		}
	}
	return out;
}

const ids_cache = new Map();
function ids_of(file) {
	if (!ids_cache.has(file)) {
		const html = readFileSync(file, 'utf8');
		ids_cache.set(file, new Set([...html.matchAll(/\sid="([^"]+)"/g)].map((m) => m[1])));
	}
	return ids_cache.get(file);
}

function target_file(path) {
	let rel = decodeURI(path.slice(base.length));
	if (rel === '' || rel.endsWith('/')) {
		rel += 'index.html';
	}
	return join(dist, rel);
}

const problems = [];
for (const file of html_files(dist)) {
	const html = readFileSync(file, 'utf8');
	for (const [, href] of html.matchAll(/\shref="([^"]+)"/g)) {
		if (!href.startsWith('/') || href.startsWith('//')) {
			continue;
		}
		const [path, hash] = href.split('#');
		if (!path.startsWith(base)) {
			problems.push(`${relative(dist, file)}: ${href} is missing the base path`);
			continue;
		}
		const target = target_file(path);
		if (!existsSync(target)) {
			problems.push(`${relative(dist, file)}: ${href} does not exist`);
			continue;
		}
		if (hash && target.endsWith('.html') && !ids_of(target).has(decodeURIComponent(hash))) {
			problems.push(`${relative(dist, file)}: ${href} has no #${hash} anchor`);
		}
	}
}

if (problems.length > 0) {
	console.error([...new Set(problems)].join('\n'));
	process.exit(1);
}
console.log('All internal links resolve.');
