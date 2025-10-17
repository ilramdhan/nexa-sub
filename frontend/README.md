# NexaTasks - Frontend

This directory contains the source code for the NexaTasks frontend. It is a modern, responsive web application built with React, Vite, and TypeScript.

## Tech Stack

-   **Framework:** [React.js](https://react.dev/)
-   **Build Tool:** [Vite](https://vitejs.dev/)
-   **Language:** [TypeScript](https://www.typescriptlang.org/)
-   **Styling:** [Tailwind CSS](https://tailwindcss.com/)
-   **UI Components:** [Shadcn/ui](https://ui.shadcn.com/)
-   **Routing:** [React Router](https://reactrouter.com/)
-   **State Management:** React Context API (`AuthContext`)
-   **API Communication:** [Axios](https://axios-http.com/)

## Folder Structure

The `src` directory is organized as follows:

```
src/
├── components/   # Reusable components (UI, Layouts, Forms)
├── context/      # React Context for global state (e.g., AuthContext)
├── lib/          # Utility functions (e.g., cn for classnames)
├── pages/        # Page components for each route
├── services/     # API service layer for communicating with the backend
└── types/        # TypeScript type definitions
```

## Getting Started

### Prerequisites

-   Node.js (version 18 or newer)
-   An instance of the [NexaTasks backend](https://github.com/your-username/nexa-sub-v2/tree/main/backend) running.

### Installation and Running

1.  **Navigate to the directory:**
    ```bash
    cd frontend
    ```

2.  **Install dependencies:**
    ```bash
    npm install
    ```

3.  **Run the development server:**
    ```bash
    npm run dev
    ```
    The application will be available at `http://localhost:5173`.

## Available Scripts

-   `npm run dev`: Starts the development server.
-   `npm run build`: Builds the application for production.
-   `npm run lint`: Lints the codebase using ESLint.
-   `npm run preview`: Serves the production build locally for preview.