import { Button } from "@/components/ui/button";
import { useAuth } from "@/context/AuthContext";
import { useNavigate, Link } from "react-router-dom";

const DashboardPage = () => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate("/login");
  };

  return (
    <div className="p-4">
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-3xl font-bold">Dashboard</h1>
        <div className="flex items-center gap-4">
          <span className="text-muted-foreground">Welcome, {user?.name}!</span>
          <Button asChild variant="ghost">
            <Link to="/profile">Profile</Link>
          </Button>
          <Button variant="outline" onClick={handleLogout}>
            Logout
          </Button>
        </div>
      </div>
      <div className="p-8 border-2 border-dashed border-muted rounded-lg">
        <h2 className="text-xl text-center text-muted-foreground">
          Task Management Area
        </h2>
        <p className="text-center text-muted-foreground mt-2">
          (Content for tasks will be implemented in the next phase)
        </p>
      </div>
    </div>
  );
};

export default DashboardPage;
