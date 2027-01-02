import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { execFileSync } from 'node:child_process';
import { defineConfig } from 'vite';

// The name of the build is the git id of the files of this folder, so that the
// same source gives the same program on any computer: a release is built twice
// and compared before it is signed. Without git, or with changes, it is the time.
function buildName() {
	const git = (...args: string[]) =>
		execFileSync('git', args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim();
	try {
		if (git('status', '--porcelain', '--', '.') === '') return git('rev-parse', 'HEAD:./');
	} catch {
		// not a git checkout
	}
	return Date.now().toString();
}

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			// Go puts this folder inside the program.
			adapter: adapter({ pages: '../dist/app', fallback: 'index.html' }),
			version: { name: buildName() }
		})
	],
	// While working on the interface: `cops server run` in one terminal, `bun --bun run dev` in another.
	server: { proxy: { '/api': { target: 'https://127.0.0.1:7070', secure: false } } }
});
