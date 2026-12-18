# User Registration Form

A Vue 3 and TypeScript frontend for entering user details and uploading a profile image. The app validates the form in the browser and submits it to a backend API.

## Requirements

- Node.js `^22.18.0` or `>=24.12.0`
- npm
- A backend API available to the browser

## Setup

From the `web` directory, install dependencies:

```sh
npm install
```

Create a `.env` file in the `web` directory and set the backend origin:

```env
VITE_API_ENDPOINT=http://localhost:8080
```

Replace the example URL with the origin of your backend. Do not include `/api` or a trailing slash; the frontend appends `/api/user` when submitting the form. Restart the Vite server after changing `.env`.

Start the development server:

```sh
npm run dev
```

Open the local URL printed by Vite in your browser.

## Available Commands

| Command | Description |
| --- | --- |
| `npm run dev` | Start the Vite development server with hot reload. |
| `npm run type-check` | Run Vue and TypeScript type checks. |
| `npm run build` | Type-check and create a production build in `dist/`. |
| `npm run preview` | Preview the production build locally. Run `npm run build` first. |

## Form and API

The form collects first and last name, email, phone, profile image, birth date, occupation, and gender. The profile image is encoded as Base64 as part of the submission.

The frontend sends a `POST` request to:

```text
${VITE_API_ENDPOINT}/api/user
```

The backend should accept the user data and profile data in the request body. A successful response with HTTP status `200` clears the form and displays a temporary success banner. Request errors are shown on the form.

Ensure the backend is running and configured to accept requests from the frontend's local development origin.

## Project Structure

```text
src/
  Mainpage.vue        Registration form, validation, and submission handling
  configs/            API endpoint configuration
  services/           Axios client and user API service
  types/              TypeScript data types
  main.ts             Vue application entry point
```
