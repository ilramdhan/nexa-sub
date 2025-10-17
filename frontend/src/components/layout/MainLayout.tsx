import { Outlet, Link, useNavigate } from "react-router-dom";
import { useAuth } from "@/context/AuthContext";
import { Button } from "@/components/ui/button";

import { Toaster } from "@/components/ui/sonner";

const MainLayout = () => {
  const { isAuthenticated, user, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    toast.success("You have been logged out.");
    navigate("/login");
  };

  return (
    <div className="min-h-screen bg-background text-foreground">
      {isAuthenticated && (
        <header className="border-b">
          <div className="container mx-auto flex h-16 items-center justify-between">
            <div className="flex items-center gap-6">
              <Link to="/dashboard" className="font-bold">
                NexaTasks
              </Link>
              <nav className="flex items-center gap-4 text-sm text-muted-foreground">
                <Link to="/dashboard" className="hover:text-foreground">Dashboard</Link>
                <Link to="/profile" className="hover:text-foreground">Profile</Link>
              </nav>
            </div>
            <div className="flex items-center gap-4">
              <span className="text-sm text-muted-foreground">{user?.name}</span>
              <Button variant="outline" size="sm" onClick={handleLogout}>
                Logout
              </Button>
            </div>
          </div>
        </header>
      )}
      <main className="container mx-auto p-4">
        <Outlet />
      </main>
      <Toaster />
    </div>
  );
};

export default MainLayout;
