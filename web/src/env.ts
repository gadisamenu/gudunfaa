import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
	API_URL: {
		description: 'Base URL of the Go API, reachable from the web server',
		schema: (value) => (value ?? 'http://localhost:8080').replace(/\/$/, '')
	}
});
