const apiEndpoint = import.meta.env.VITE_API_ENDPOINT?.trim()

if (!apiEndpoint) {
    throw new Error('VITE_API_ENDPOINT is missing. Set it in the web/.env file.')
}

export default {
    API_ENDPOINT: apiEndpoint.replace(/\/+$/, ''),
}