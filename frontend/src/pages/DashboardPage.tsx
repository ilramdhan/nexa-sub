import { getTasks } from "@/services/taskService";
import type { Task } from "@/types/task";
import { useEffect, useState } from "react";

const DashboardPage = () => {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const fetchTasks = async () => {
      try {
        // Reset states
        setError("");
        setIsLoading(true);

        const params = new URLSearchParams({ page: "1", limit: "10" });
        const response = await getTasks(params);
        setTasks(response.tasks || []);
      } catch (err: any) {
        if (err.response?.status === 401) {
          setError("Your session may have expired. Please log in again.");
        } else {
          setError("Failed to fetch tasks.");
        }
        console.error(err);
      } finally {
        setIsLoading(false);
      }
    };

    fetchTasks();
  }, []);

  return (
    <div>
      <h1 className="text-3xl font-bold mb-6">My Tasks</h1>
      {isLoading && <p>Loading tasks...</p>}
      {error && <p className="text-red-500">{error}</p>}
      {!isLoading && !error && (
        <div className="space-y-4">
          {tasks.length > 0 ? (
            tasks.map((task) => (
              <div key={task.id} className="p-4 border rounded-lg shadow-sm">
                <h3 className="font-semibold">{task.title}</h3>
                <p className="text-sm text-muted-foreground mt-1">{task.description}</p>
                <div className="text-xs text-muted-foreground mt-2 flex justify-between items-center">
                  <span className={`px-2 py-1 rounded-full text-white ${task.status === 'To Do' ? 'bg-yellow-500' : task.status === 'In Progress' ? 'bg-blue-500' : 'bg-green-500'}`}>
                    {task.status}
                  </span>
                  <span>
                    Deadline: {task.deadline ? new Date(task.deadline).toLocaleDateString() : 'N/A'}
                  </span>
                </div>
              </div>
            ))
          ) : (
            <div className="text-center py-12">
              <p className="text-muted-foreground">No tasks found. Time to create one!</p>
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export default DashboardPage;
