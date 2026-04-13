import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import Navbar from '../components/Navbar';
import TaskModal from '../components/TaskModal';
import { projectsAPI, tasksAPI } from '../services/api';
import type { Project, Task } from '../types';

const ProjectDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [project, setProject] = useState<Project | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [showTaskModal, setShowTaskModal] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | undefined>();
  const [statusFilter, setStatusFilter] = useState<string>('');

  useEffect(() => {
    if (id) {
      loadProject();
    }
  }, [id]);

  const loadProject = async () => {
    try {
      const response = await projectsAPI.get(id!);
      setProject(response.data);
      setTasks(response.data.tasks || []);
    } catch (err: any) {
      if (err.response?.status === 403 || err.response?.status === 404) {
        setError('Project not found or access denied');
      } else {
        setError('Failed to load project');
      }
    } finally {
      setLoading(false);
    }
  };

  const handleCreateTask = async (data: any) => {
    await tasksAPI.create(id!, data);
    loadProject();
  };

  const handleUpdateTask = async (taskId: string, data: any) => {
    await tasksAPI.update(taskId, data);
    loadProject();
  };

  const handleDeleteTask = async (taskId: string) => {
    if (confirm('Are you sure you want to delete this task?')) {
      try {
        await tasksAPI.delete(taskId);
        loadProject();
      } catch (err) {
        setError('Failed to delete task');
      }
    }
  };

  const handleStatusChange = async (task: Task, newStatus: string) => {
    // Optimistic update
    setTasks(tasks.map(t => t.id === task.id ? { ...t, status: newStatus as any } : t));
    
    try {
      await tasksAPI.update(task.id, { status: newStatus });
    } catch (err) {
      // Revert on error
      setTasks(tasks);
      setError('Failed to update task status');
    }
  };

  const filteredTasks = statusFilter
    ? tasks.filter(t => t.status === statusFilter)
    : tasks;

  const tasksByStatus = {
    todo: filteredTasks.filter(t => t.status === 'todo'),
    in_progress: filteredTasks.filter(t => t.status === 'in_progress'),
    done: filteredTasks.filter(t => t.status === 'done'),
  };

  if (loading) {
    return (
      <>
        <Navbar />
        <div style={styles.container}>
          <div style={styles.loading}>Loading...</div>
        </div>
      </>
    );
  }

  if (error && !project) {
    return (
      <>
        <Navbar />
        <div style={styles.container}>
          <div style={styles.error}>{error}</div>
          <button onClick={() => navigate('/projects')} style={styles.backBtn}>
            Back to Projects
          </button>
        </div>
      </>
    );
  }

  return (
    <>
      <Navbar />
      <div style={styles.container}>
        <div style={styles.header}>
          <div>
            <button onClick={() => navigate('/projects')} style={styles.backBtn}>
              ← Back
            </button>
            <h1 style={styles.title}>{project?.name}</h1>
            {project?.description && <p style={styles.description}>{project.description}</p>}
          </div>
          <button onClick={() => { setEditingTask(undefined); setShowTaskModal(true); }} style={styles.createBtn}>
            + New Task
          </button>
        </div>

        {error && <div style={styles.errorBanner}>{error}</div>}

        <div style={styles.filters}>
          <button
            onClick={() => setStatusFilter('')}
            style={statusFilter === '' ? styles.filterBtnActive : styles.filterBtn}
          >
            All
          </button>
          <button
            onClick={() => setStatusFilter('todo')}
            style={statusFilter === 'todo' ? styles.filterBtnActive : styles.filterBtn}
          >
            To Do
          </button>
          <button
            onClick={() => setStatusFilter('in_progress')}
            style={statusFilter === 'in_progress' ? styles.filterBtnActive : styles.filterBtn}
          >
            In Progress
          </button>
          <button
            onClick={() => setStatusFilter('done')}
            style={statusFilter === 'done' ? styles.filterBtnActive : styles.filterBtn}
          >
            Done
          </button>
        </div>

        {filteredTasks.length === 0 ? (
          <div style={styles.empty}>
            <p>No tasks yet. Create your first task to get started!</p>
          </div>
        ) : (
          <div style={styles.columns}>
            {Object.entries(tasksByStatus).map(([status, statusTasks]) => (
              <div key={status} style={styles.column}>
                <h3 style={styles.columnTitle}>
                  {status === 'todo' ? 'To Do' : status === 'in_progress' ? 'In Progress' : 'Done'}
                  <span style={styles.count}>{statusTasks.length}</span>
                </h3>
                <div style={styles.taskList}>
                  {statusTasks.map((task) => (
                    <div key={task.id} style={styles.taskCard}>
                      <div style={styles.taskHeader}>
                        <h4 style={styles.taskTitle}>{task.title}</h4>
                        <span style={{
                          ...styles.priorityBadge,
                          backgroundColor: task.priority === 'high' ? '#fee' : task.priority === 'medium' ? '#fef3c7' : '#e0f2fe',
                          color: task.priority === 'high' ? '#c33' : task.priority === 'medium' ? '#92400e' : '#075985',
                        }}>
                          {task.priority}
                        </span>
                      </div>
                      {task.description && <p style={styles.taskDesc}>{task.description}</p>}
                      {task.due_date && (
                        <p style={styles.dueDate}>
                          Due: {new Date(task.due_date).toLocaleDateString()}
                        </p>
                      )}
                      <div style={styles.taskActions}>
                        <select
                          value={task.status}
                          onChange={(e) => handleStatusChange(task, e.target.value)}
                          style={styles.statusSelect}
                        >
                          <option value="todo">To Do</option>
                          <option value="in_progress">In Progress</option>
                          <option value="done">Done</option>
                        </select>
                        <button
                          onClick={() => { setEditingTask(task); setShowTaskModal(true); }}
                          style={styles.editBtn}
                        >
                          Edit
                        </button>
                        <button
                          onClick={() => handleDeleteTask(task.id)}
                          style={styles.deleteBtn}
                        >
                          Delete
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        )}

        {showTaskModal && (
          <TaskModal
            task={editingTask}
            projectId={id!}
            onClose={() => { setShowTaskModal(false); setEditingTask(undefined); }}
            onSave={editingTask ? (data) => handleUpdateTask(editingTask.id, data) : handleCreateTask}
          />
        )}
      </div>
    </>
  );
};

const styles: Record<string, React.CSSProperties> = {
  container: {
    maxWidth: '1400px',
    margin: '0 auto',
    padding: '2rem 1rem',
  },
  header: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'flex-start',
    marginBottom: '2rem',
    flexWrap: 'wrap',
    gap: '1rem',
  },
  backBtn: {
    backgroundColor: 'transparent',
    border: 'none',
    color: '#2563eb',
    cursor: 'pointer',
    fontSize: '1rem',
    marginBottom: '0.5rem',
    padding: '0.5rem',
  },
  title: {
    margin: '0 0 0.5rem 0',
    fontSize: '2rem',
  },
  description: {
    margin: 0,
    color: '#666',
  },
  createBtn: {
    backgroundColor: '#2563eb',
    color: 'white',
    border: 'none',
    padding: '0.75rem 1.5rem',
    borderRadius: '4px',
    cursor: 'pointer',
    fontSize: '1rem',
    fontWeight: '500',
  },
  loading: {
    textAlign: 'center',
    padding: '3rem',
    fontSize: '1.2rem',
    color: '#666',
  },
  error: {
    backgroundColor: '#fee',
    color: '#c33',
    padding: '1rem',
    borderRadius: '4px',
    marginBottom: '1rem',
  },
  errorBanner: {
    backgroundColor: '#fee',
    color: '#c33',
    padding: '1rem',
    borderRadius: '4px',
    marginBottom: '1rem',
  },
  filters: {
    display: 'flex',
    gap: '0.5rem',
    marginBottom: '2rem',
    flexWrap: 'wrap',
  },
  filterBtn: {
    padding: '0.5rem 1rem',
    border: '1px solid #ddd',
    borderRadius: '4px',
    backgroundColor: 'white',
    cursor: 'pointer',
  },
  filterBtnActive: {
    padding: '0.5rem 1rem',
    border: '1px solid #2563eb',
    borderRadius: '4px',
    backgroundColor: '#2563eb',
    color: 'white',
    cursor: 'pointer',
  },
  empty: {
    textAlign: 'center',
    padding: '3rem',
    backgroundColor: '#f9fafb',
    borderRadius: '8px',
    color: '#666',
  },
  columns: {
    display: 'grid',
    gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
    gap: '1.5rem',
  },
  column: {
    backgroundColor: '#f9fafb',
    borderRadius: '8px',
    padding: '1rem',
  },
  columnTitle: {
    margin: '0 0 1rem 0',
    fontSize: '1.25rem',
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  count: {
    fontSize: '0.875rem',
    backgroundColor: '#e5e7eb',
    padding: '0.25rem 0.5rem',
    borderRadius: '12px',
  },
  taskList: {
    display: 'flex',
    flexDirection: 'column',
    gap: '1rem',
  },
  taskCard: {
    backgroundColor: 'white',
    padding: '1rem',
    borderRadius: '6px',
    boxShadow: '0 1px 3px rgba(0, 0, 0, 0.1)',
  },
  taskHeader: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'flex-start',
    marginBottom: '0.5rem',
    gap: '0.5rem',
  },
  taskTitle: {
    margin: 0,
    fontSize: '1rem',
    flex: 1,
  },
  priorityBadge: {
    fontSize: '0.75rem',
    padding: '0.25rem 0.5rem',
    borderRadius: '4px',
    textTransform: 'uppercase',
    fontWeight: '500',
  },
  taskDesc: {
    margin: '0 0 0.5rem 0',
    color: '#666',
    fontSize: '0.875rem',
  },
  dueDate: {
    margin: '0 0 0.75rem 0',
    fontSize: '0.875rem',
    color: '#999',
  },
  taskActions: {
    display: 'flex',
    gap: '0.5rem',
    flexWrap: 'wrap',
  },
  statusSelect: {
    flex: 1,
    padding: '0.375rem',
    border: '1px solid #ddd',
    borderRadius: '4px',
    fontSize: '0.875rem',
  },
  editBtn: {
    padding: '0.375rem 0.75rem',
    border: '1px solid #ddd',
    borderRadius: '4px',
    backgroundColor: 'white',
    cursor: 'pointer',
    fontSize: '0.875rem',
  },
  deleteBtn: {
    padding: '0.375rem 0.75rem',
    border: '1px solid #fee',
    borderRadius: '4px',
    backgroundColor: '#fee',
    color: '#c33',
    cursor: 'pointer',
    fontSize: '0.875rem',
  },
};

export default ProjectDetail;
