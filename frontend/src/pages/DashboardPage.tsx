import { getTasks, deleteTask } from "@/services/taskService";
import type { Task, PaginatedTasksResponse } from "@/types/task";
import { useEffect, useState, useMemo } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { toast } from "sonner";
import { PlusCircle, Search } from "lucide-react";
import TaskForm from "@/components/TaskForm";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { MoreHorizontal } from "lucide-react";
import ConfirmationDialog from "@/components/ConfirmationDialog";

const useDebounce = (value: string, delay: number) => {
  const [debouncedValue, setDebouncedValue] = useState(value);

  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedValue(value);
    }, delay);

    return () => {
      clearTimeout(handler);
    };
  }, [value, delay]);

  return debouncedValue;
};

const DashboardPage = () => {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  // State for filters and pagination
  const [statusFilter, setStatusFilter] = useState("all");
  const [searchTerm, setSearchTerm] = useState("");
  const [sortBy, setSortBy] = useState("created_at desc");
  const [pagination, setPagination] = useState<Omit<PaginatedTasksResponse, 'tasks'>>({ total: 0, page: 1, limit: 5 });

  // State for the form dialog
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [taskToEdit, setTaskToEdit] = useState<Task | null>(null);
  
  // State for delete confirmation
  const [isConfirmOpen, setIsConfirmOpen] = useState(false);
  const [taskToDelete, setTaskToDelete] = useState<number | null>(null);

  const debouncedSearchTerm = useDebounce(searchTerm, 500);

  const fetchTasks = useMemo(() => async () => {
    try {
      setError("");
      setIsLoading(true);
      const params = new URLSearchParams();
      params.append("page", pagination.page.toString());
      params.append("limit", pagination.limit.toString());
      if (statusFilter !== "all") {
        params.append("status", statusFilter);
      }
      if (debouncedSearchTerm) {
        params.append("search", debouncedSearchTerm);
      }
      params.append("sort_by", sortBy);

      const response = await getTasks(params);
      setTasks(response.tasks || []);
      setPagination({ total: response.total, page: response.page, limit: response.limit });
    } catch (err: any) {
      const errorMessage = "Failed to fetch tasks. Please try again later.";
      setError(errorMessage);
      toast.error(errorMessage);
      console.error(err);
    } finally {
      setIsLoading(false);
    }
  }, [pagination.page, pagination.limit, statusFilter, debouncedSearchTerm, sortBy]);

  useEffect(() => {
    fetchTasks();
  }, [fetchTasks]);

  const handleTaskSaved = (savedTask: Task) => {
    const isEditing = tasks.some(task => task.id === savedTask.id);
    if (isEditing) {
      setTasks(tasks.map(task => task.id === savedTask.id ? savedTask : task));
    } else {
      fetchTasks();
    }
  };

  const handleLimitChange = (limit: string) => {
    setPagination(p => ({ ...p, limit: parseInt(limit, 10), page: 1 })); // Reset to page 1
  };

  const openCreateForm = () => {
    setTaskToEdit(null);
    setIsFormOpen(true);
  };

  const openEditForm = (task: Task) => {
    setTaskToEdit(task);
    setIsFormOpen(true);
  };

  const handleDeleteRequest = (taskId: number) => {
    setTaskToDelete(taskId);
    setIsConfirmOpen(true);
  };

  const handleConfirmDelete = async () => {
    if (taskToDelete === null) return;

    try {
      await deleteTask(taskToDelete);
      toast.success("Task deleted successfully!");
      fetchTasks(); // Refetch to get the updated list
    } catch (err) {
      toast.error("Failed to delete task.");
      console.error(err);
    } finally {
      setTaskToDelete(null);
    }
  };

  const totalPages = Math.ceil(pagination.total / pagination.limit);

  return (
    <div className="p-2 sm:p-4">
      <div className="flex flex-col gap-4 mb-6 sm:flex-row sm:justify-between sm:items-center">
        <h1 className="text-2xl sm:text-3xl font-bold">My Tasks</h1>
        <Button onClick={openCreateForm}>
          <PlusCircle className="mr-2 h-4 w-4" /> Create Task
        </Button>
      </div>

      {/* Filter and Search Controls */}
      <div className="flex flex-col md:flex-row gap-4 mb-6">
        <div className="relative w-full md:max-w-sm">
          <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
          <Input
            type="search"
            placeholder="Search by title or description..."
            className="pl-8 w-full"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </div>
        <Select value={statusFilter} onValueChange={setStatusFilter}>
          <SelectTrigger className="w-full md:w-[180px]">
            <SelectValue placeholder="Filter by status" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All Statuses</SelectItem>
            <SelectItem value="To Do">To Do</SelectItem>
            <SelectItem value="In Progress">In Progress</SelectItem>
            <SelectItem value="Done">Done</SelectItem>
          </SelectContent>
        </Select>
        <Select value={sortBy} onValueChange={setSortBy}>
          <SelectTrigger className="w-full md:w-[180px]">
            <SelectValue placeholder="Sort by" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="created_at desc">Newest First</SelectItem>
            <SelectItem value="deadline asc">Deadline Soonest</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {isLoading && <p>Loading tasks...</p>}
      {error && <p className="text-red-500">{error}</p>}
      {!isLoading && !error && (
        <div className="space-y-4">
          {tasks.length > 0 ? (
            tasks.map((task) => (
              <div key={task.id} className="relative p-4 border rounded-lg shadow-sm">
                <div className="absolute top-2 right-2">
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" className="h-8 w-8 p-0">
                        <span className="sr-only">Open menu</span>
                        <MoreHorizontal className="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem onClick={() => openEditForm(task)}>Edit</DropdownMenuItem>
                      <DropdownMenuItem onClick={() => handleDeleteRequest(task.id)} className="text-red-500 focus:text-red-500">Delete</DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
                <div className="pr-8">
                  <h3 className="font-semibold">{task.title}</h3>
                  <p className="text-sm text-muted-foreground mt-1 break-words">{task.description}</p>
                  <div className="text-xs text-muted-foreground mt-2 flex flex-col items-start gap-2 sm:flex-row sm:items-center sm:gap-4">
                    <span className={`px-2 py-1 rounded-full text-white ${task.status === 'To Do' ? 'bg-yellow-500' : task.status === 'In Progress' ? 'bg-blue-500' : 'bg-green-500'}`}>
                      {task.status}
                    </span>
                    <span>
                      Deadline: {task.deadline ? new Date(task.deadline).toLocaleDateString() : 'N/A'}
                    </span>
                  </div>
                </div>
              </div>
            ))
          ) : (
            <div className="text-center py-12 border-2 border-dashed rounded-lg">
              <p className="text-muted-foreground">No tasks found for the current filters.</p>
              <Button variant="link" onClick={openCreateForm}>Create your first task</Button>
            </div>
          )}
        </div>
      )}

      {/* Pagination Controls */}
      {totalPages > 1 && (
         <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mt-8">
          <div className="flex items-center space-x-2">
              <p className="text-sm text-muted-foreground">Rows per page</p>
              <Select
                  value={`${pagination.limit}`}
                  onValueChange={(value) => handleLimitChange(value)}
              >
                  <SelectTrigger className="h-8 w-[70px]">
                      <SelectValue placeholder={pagination.limit} />
                  </SelectTrigger>
                  <SelectContent side="top">
                      {[5, 10, 25, 50].map((pageSize) => (
                          <SelectItem key={pageSize} value={`${pageSize}`}>
                              {pageSize}
                          </SelectItem>
                      ))}
                  </SelectContent>
              </Select>
          </div>
          <div className="flex items-center justify-center space-x-2">
              <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setPagination(p => ({ ...p, page: p.page - 1 }))}
                  disabled={pagination.page <= 1}
              >
                  Previous
              </Button>
              <span className="text-sm">
                  Page {pagination.page} of {totalPages}
              </span>
              <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setPagination(p => ({ ...p, page: p.page + 1 }))}
                  disabled={pagination.page >= totalPages}
              >
                  Next
              </Button>
          </div>
      </div>
      )}

      <TaskForm
        open={isFormOpen}
        onOpenChange={setIsFormOpen}
        onTaskSaved={handleTaskSaved}
        taskToEdit={taskToEdit}
      />
      
      <ConfirmationDialog
        open={isConfirmOpen}
        onOpenChange={setIsConfirmOpen}
        onConfirm={handleConfirmDelete}
        title="Are you absolutely sure?"
        description="This action cannot be undone. This will permanently delete the task."
      />
    </div>
  );
};

export default DashboardPage;
