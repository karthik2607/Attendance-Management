import { useState, useEffect } from 'react';
import { User, Calendar, BarChart3, QrCode, MapPin, Clock, Users, BookOpen, LogOut, Menu, X } from 'lucide-react';

const API_URL = 'http://localhost:8080/api';

// Mock data for demo
const DEMO_USERS = {
  admin: { email: 'admin@school.com', password: 'admin123', role: 'admin' },
  teacher: { email: 'teacher@school.com', password: 'teacher123', role: 'teacher' },
  student: { email: 'student@school.com', password: 'student123', role: 'student' }
};

function App() {
  const [currentUser, setCurrentUser] = useState(null);
  const [token, setToken] = useState(null);
  const [currentPage, setCurrentPage] = useState('dashboard');
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const [classes, setClasses] = useState([]);
  const [attendance, setAttendance] = useState([]);
  const [stats, setStats] = useState(null);
  const [selectedClass, setSelectedClass] = useState(null);
  const [qrCode, setQrCode] = useState(null);

  useEffect(() => {
    const savedToken = localStorage.getItem('token');
    const savedUser = localStorage.getItem('user');
    if (savedToken && savedUser) {
      setToken(savedToken);
      setCurrentUser(JSON.parse(savedUser));
      loadData(savedToken);
    }
  }, []);

  const loadData = async (authToken) => {
    try {
      const classesRes = await fetch(`${API_URL}/classes`, {
        headers: { Authorization: `Bearer ${authToken}` }
      });
      if (classesRes.ok) {
        const classesData = await classesRes.json();
        setClasses(classesData || []);
      }

      const attendanceRes = await fetch(`${API_URL}/attendance`, {
        headers: { Authorization: `Bearer ${authToken}` }
      });
      if (attendanceRes.ok) {
        const attendanceData = await attendanceRes.json();
        setAttendance(attendanceData || []);
      }
    } catch (error) {
      console.error('Error loading data:', error);
    }
  };

  const login = async (email, password) => {
    try {
      const response = await fetch(`${API_URL}/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      });

      if (!response.ok) throw new Error('Login failed');

      const data = await response.json();
      setToken(data.token);
      setCurrentUser(data.user);
      localStorage.setItem('token', data.token);
      localStorage.setItem('user', JSON.stringify(data.user));
      await loadData(data.token);
    } catch (error) {
      console.error('Login error:', error);
      alert('Login failed. Please check your credentials.');
    }
  };

  const logout = () => {
    setToken(null);
    setCurrentUser(null);
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    setClasses([]);
    setAttendance([]);
    setStats(null);
  };

  const markAttendance = async (classId, status) => {
    try {
      const response = await fetch(`${API_URL}/attendance/mark`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`
        },
        body: JSON.stringify({
          class_id: classId,
          student_id: currentUser.id,
          status: status,
          latitude: 13.0827,
          longitude: 80.2707
        })
      });

      if (response.ok) {
        alert('Attendance marked successfully!');
        await loadData(token);
      }
    } catch (error) {
      console.error('Error marking attendance:', error);
    }
  };

  const generateQR = async (classId) => {
    try {
      const response = await fetch(`${API_URL}/attendance/qr/${classId}`, {
        headers: { Authorization: `Bearer ${token}` }
      });
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      setQrCode(url);
      setSelectedClass(classId);
    } catch (error) {
      console.error('Error generating QR:', error);
    }
  };

  const createClass = async (classData) => {
    try {
      const response = await fetch(`${API_URL}/classes`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`
        },
        body: JSON.stringify(classData)
      });

      if (response.ok) {
        alert('Class created successfully!');
        await loadData(token);
      }
    } catch (error) {
      console.error('Error creating class:', error);
    }
  };

  if (!currentUser) {
    return <LoginPage onLogin={login} />;
  }

  return (
    <div className="flex h-screen bg-gray-50">
      {/* Sidebar */}
      <aside className={`${sidebarOpen ? 'w-64' : 'w-20'} bg-gradient-to-b from-indigo-600 to-indigo-800 text-white transition-all duration-300 flex flex-col`}>
        <div className="p-4 flex items-center justify-between border-b border-indigo-500">
          {sidebarOpen && <h1 className="text-xl font-bold">AttendEase</h1>}
          <button onClick={() => setSidebarOpen(!sidebarOpen)} className="p-2 hover:bg-indigo-700 rounded">
            {sidebarOpen ? <X size={20} /> : <Menu size={20} />}
          </button>
        </div>

        <nav className="flex-1 p-4 space-y-2">
          <NavItem icon={<BarChart3 size={20} />} label="Dashboard" active={currentPage === 'dashboard'} 
                   onClick={() => setCurrentPage('dashboard')} collapsed={!sidebarOpen} />
          <NavItem icon={<BookOpen size={20} />} label="Classes" active={currentPage === 'classes'} 
                   onClick={() => setCurrentPage('classes')} collapsed={!sidebarOpen} />
          <NavItem icon={<Calendar size={20} />} label="Attendance" active={currentPage === 'attendance'} 
                   onClick={() => setCurrentPage('attendance')} collapsed={!sidebarOpen} />
          {currentUser.role === 'teacher' && (
            <NavItem icon={<QrCode size={20} />} label="QR Code" active={currentPage === 'qr'} 
                     onClick={() => setCurrentPage('qr')} collapsed={!sidebarOpen} />
          )}
          {currentUser.role === 'admin' && (
            <NavItem icon={<Users size={20} />} label="Users" active={currentPage === 'users'} 
                     onClick={() => setCurrentPage('users')} collapsed={!sidebarOpen} />
          )}
        </nav>

        <div className="p-4 border-t border-indigo-500">
          <div className={`flex items-center ${sidebarOpen ? 'justify-between' : 'justify-center'}`}>
            {sidebarOpen && (
              <div>
                <p className="font-semibold">{currentUser.name}</p>
                <p className="text-xs text-indigo-200 capitalize">{currentUser.role}</p>
              </div>
            )}
            <button onClick={logout} className="p-2 hover:bg-indigo-700 rounded" title="Logout">
              <LogOut size={20} />
            </button>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 overflow-auto">
        <header className="bg-white shadow-sm p-6">
          <h2 className="text-2xl font-bold text-gray-800">
            {currentPage === 'dashboard' && 'Dashboard'}
            {currentPage === 'classes' && 'Classes'}
            {currentPage === 'attendance' && 'Attendance Records'}
            {currentPage === 'qr' && 'QR Code Generator'}
            {currentPage === 'users' && 'User Management'}
          </h2>
        </header>

        <div className="p-6">
          {currentPage === 'dashboard' && (
            <Dashboard user={currentUser} classes={classes} attendance={attendance} />
          )}
          {currentPage === 'classes' && (
            <ClassesPage user={currentUser} classes={classes} onCreateClass={createClass} />
          )}
          {currentPage === 'attendance' && (
            <AttendancePage user={currentUser} attendance={attendance} classes={classes} onMarkAttendance={markAttendance} />
          )}
          {currentPage === 'qr' && currentUser.role === 'teacher' && (
            <QRPage classes={classes} onGenerateQR={generateQR} qrCode={qrCode} selectedClass={selectedClass} />
          )}
          {currentPage === 'users' && currentUser.role === 'admin' && (
            <UsersPage token={token} />
          )}
        </div>
      </main>
    </div>
  );
}

function NavItem({ icon, label, active, onClick, collapsed }) {
  return (
    <button
      onClick={onClick}
      className={`w-full flex items-center ${collapsed ? 'justify-center' : 'space-x-3'} p-3 rounded-lg transition-colors ${
        active ? 'bg-indigo-700' : 'hover:bg-indigo-700/50'
      }`}
      title={collapsed ? label : ''}
    >
      {icon}
      {!collapsed && <span>{label}</span>}
    </button>
  );
}

function LoginPage({ onLogin }) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');

  const handleSubmit = (e) => {
    e.preventDefault();
    onLogin(email, password);
  };

  const quickLogin = (role) => {
    const user = DEMO_USERS[role];
    onLogin(user.email, user.password);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-indigo-600 via-purple-600 to-pink-500 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-2xl p-8 w-full max-w-md">
        <div className="text-center mb-8">
          <div className="inline-block p-3 bg-indigo-100 rounded-full mb-4">
            <User size={40} className="text-indigo-600" />
          </div>
          <h1 className="text-3xl font-bold text-gray-800">AttendEase</h1>
          <p className="text-gray-600 mt-2">Smart Attendance Management</p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
              placeholder="your@email.com"
              required
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">Password</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
              placeholder="••••••••"
              required
            />
          </div>

          <button
            type="submit"
            className="w-full bg-indigo-600 text-white py-3 rounded-lg font-semibold hover:bg-indigo-700 transition-colors"
          >
            Login
          </button>
        </form>

        <div className="mt-6">
          <p className="text-center text-sm text-gray-600 mb-3">Quick Login (Demo)</p>
          <div className="space-y-2">
            <button onClick={() => quickLogin('admin')} className="w-full bg-purple-100 text-purple-700 py-2 rounded-lg hover:bg-purple-200 transition-colors text-sm">
              Login as Admin
            </button>
            <button onClick={() => quickLogin('teacher')} className="w-full bg-blue-100 text-blue-700 py-2 rounded-lg hover:bg-blue-200 transition-colors text-sm">
              Login as Teacher
            </button>
            <button onClick={() => quickLogin('student')} className="w-full bg-green-100 text-green-700 py-2 rounded-lg hover:bg-green-200 transition-colors text-sm">
              Login as Student
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

function Dashboard({ user, classes, attendance }) {
  const stats = [
    { label: 'Total Classes', value: classes.length, icon: <BookOpen size={24} />, color: 'bg-blue-500' },
    { label: 'Attended', value: attendance.filter(a => a.status === 'present').length, icon: <Calendar size={24} />, color: 'bg-green-500' },
    { label: 'Attendance Rate', value: attendance.length > 0 ? `${Math.round((attendance.filter(a => a.status === 'present').length / attendance.length) * 100)}%` : '0%', icon: <BarChart3 size={24} />, color: 'bg-purple-500' },
    { label: 'This Week', value: attendance.filter(a => new Date(a.date) >= new Date(Date.now() - 7 * 24 * 60 * 60 * 1000)).length, icon: <Clock size={24} />, color: 'bg-orange-500' }
  ];

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {stats.map((stat, idx) => (
          <div key={idx} className="bg-white rounded-xl shadow-md p-6 flex items-center space-x-4">
            <div className={`${stat.color} text-white p-3 rounded-lg`}>
              {stat.icon}
            </div>
            <div>
              <p className="text-gray-600 text-sm">{stat.label}</p>
              <p className="text-2xl font-bold text-gray-800">{stat.value}</p>
            </div>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white rounded-xl shadow-md p-6">
          <h3 className="text-lg font-semibold mb-4">Recent Classes</h3>
          <div className="space-y-3">
            {classes.slice(0, 5).map((cls) => (
              <div key={cls.id} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                <div>
                  <p className="font-medium">{cls.name}</p>
                  <p className="text-sm text-gray-600">{cls.code}</p>
                </div>
                <MapPin size={20} className="text-indigo-600" />
              </div>
            ))}
            {classes.length === 0 && (
              <p className="text-gray-500 text-center py-8">No classes yet</p>
            )}
          </div>
        </div>

        <div className="bg-white rounded-xl shadow-md p-6">
          <h3 className="text-lg font-semibold mb-4">Recent Attendance</h3>
          <div className="space-y-3">
            {attendance.slice(0, 5).map((att) => (
              <div key={att.id} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                <div>
                  <p className="font-medium">{att.class_name}</p>
                  <p className="text-sm text-gray-600">{att.date}</p>
                </div>
                <span className={`px-3 py-1 rounded-full text-sm font-medium ${
                  att.status === 'present' ? 'bg-green-100 text-green-700' :
                  att.status === 'late' ? 'bg-yellow-100 text-yellow-700' :
                  'bg-red-100 text-red-700'
                }`}>
                  {att.status}
                </span>
              </div>
            ))}
            {attendance.length === 0 && (
              <p className="text-gray-500 text-center py-8">No attendance records</p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function ClassesPage({ user, classes, onCreateClass }) {
  const [showForm, setShowForm] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    code: '',
    schedule: '',
    location: '',
    latitude: 13.0827,
    longitude: 80.2707
  });

  const handleSubmit = (e) => {
    e.preventDefault();
    onCreateClass(formData);
    setShowForm(false);
    setFormData({ name: '', code: '', schedule: '', location: '', latitude: 13.0827, longitude: 80.2707 });
  };

  return (
    <div className="space-y-6">
      {(user.role === 'teacher' || user.role === 'admin') && (
        <button
          onClick={() => setShowForm(!showForm)}
          className="bg-indigo-600 text-white px-6 py-3 rounded-lg font-semibold hover:bg-indigo-700 transition-colors"
        >
          {showForm ? 'Cancel' : '+ Create New Class'}
        </button>
      )}

      {showForm && (
        <div className="bg-white rounded-xl shadow-md p-6">
          <h3 className="text-lg font-semibold mb-4">Create New Class</h3>
          <form onSubmit={handleSubmit} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <input
              type="text"
              placeholder="Class Name"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
              required
            />
            <input
              type="text"
              placeholder="Class Code"
              value={formData.code}
              onChange={(e) => setFormData({ ...formData, code: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
              required
            />
            <input
              type="text"
              placeholder="Schedule (e.g., Mon-Wed 10:00 AM)"
              value={formData.schedule}
              onChange={(e) => setFormData({ ...formData, schedule: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
            />
            <input
              type="text"
              placeholder="Location"
              value={formData.location}
              onChange={(e) => setFormData({ ...formData, location: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
            />
            <button type="submit" className="md:col-span-2 bg-indigo-600 text-white py-2 rounded-lg font-semibold hover:bg-indigo-700">
              Create Class
            </button>
          </form>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {classes.map((cls) => (
          <div key={cls.id} className="bg-white rounded-xl shadow-md p-6 hover:shadow-lg transition-shadow">
            <div className="flex items-start justify-between mb-4">
              <div>
                <h3 className="text-xl font-semibold text-gray-800">{cls.name}</h3>
                <p className="text-sm text-gray-600">{cls.code}</p>
              </div>
              <BookOpen className="text-indigo-600" size={24} />
            </div>
            <div className="space-y-2 text-sm text-gray-600">
              <div className="flex items-center space-x-2">
                <User size={16} />
                <span>{cls.teacher_name}</span>
              </div>
              {cls.schedule && (
                <div className="flex items-center space-x-2">
                  <Clock size={16} />
                  <span>{cls.schedule}</span>
                </div>
              )}
              {cls.location && (
                <div className="flex items-center space-x-2">
                  <MapPin size={16} />
                  <span>{cls.location}</span>
                </div>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

function AttendancePage({ user, attendance, classes, onMarkAttendance }) {
  const [selectedClassId, setSelectedClassId] = useState('');
  const [selectedDate, setSelectedDate] = useState(new Date().toISOString().split('T')[0]);

  const filteredAttendance = attendance.filter(att => {
    let match = true;
    if (selectedClassId) match = match && att.class_id === parseInt(selectedClassId);
    if (selectedDate) match = match && att.date === selectedDate;
    return match;
  });

  return (
    <div className="space-y-6">
      {user.role === 'student' && (
        <div className="bg-white rounded-xl shadow-md p-6">
          <h3 className="text-lg font-semibold mb-4">Mark Attendance</h3>
          <div className="flex flex-wrap gap-4">
            <select
              value={selectedClassId}
              onChange={(e) => setSelectedClassId(e.target.value)}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
            >
              <option value="">Select Class</option>
              {classes.map((cls) => (
                <option key={cls.id} value={cls.id}>{cls.name}</option>
              ))}
            </select>
            <button
              onClick={() => selectedClassId && onMarkAttendance(parseInt(selectedClassId), 'present')}
              className="bg-green-600 text-white px-6 py-2 rounded-lg font-semibold hover:bg-green-700 disabled:bg-gray-400"
              disabled={!selectedClassId}
            >
              Mark Present
            </button>
          </div>
        </div>
      )}

      <div className="bg-white rounded-xl shadow-md p-6">
        <h3 className="text-lg font-semibold mb-4">Filters</h3>
        <div className="flex flex-wrap gap-4">
          <select
            value={selectedClassId}
            onChange={(e) => setSelectedClassId(e.target.value)}
            className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
          >
            <option value="">All Classes</option>
            {classes.map((cls) => (
              <option key={cls.id} value={cls.id}>{cls.name}</option>
            ))}
          </select>
          <input
            type="date"
            value={selectedDate}
            onChange={(e) => setSelectedDate(e.target.value)}
            className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
          />
        </div>
      </div>

      <div className="bg-white rounded-xl shadow-md overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Student</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Class</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Date</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Time</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-200">
            {filteredAttendance.map((att) => (
              <tr key={att.id} className="hover:bg-gray-50">
                <td className="px-6 py-4 whitespace-nowrap">{att.student_name}</td>
                <td className="px-6 py-4 whitespace-nowrap">{att.class_name}</td>
                <td className="px-6 py-4 whitespace-nowrap">{att.date}</td>
                <td className="px-6 py-4 whitespace-nowrap">
                  <span className={`px-3 py-1 rounded-full text-sm font-medium ${
                    att.status === 'present' ? 'bg-green-100 text-green-700' :
                    att.status === 'late' ? 'bg-yellow-100 text-yellow-700' :
                    'bg-red-100 text-red-700'
                  }`}>
                    {att.status}
                  </span>
                </td>
                <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                  {new Date(att.check_in_time).toLocaleTimeString()}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {filteredAttendance.length === 0 && (
          <div className="text-center py-12 text-gray-500">
            No attendance records found
          </div>
        )}
      </div>
    </div>
  );
}

function QRPage({ classes, onGenerateQR, qrCode, selectedClass }) {
  const [classId, setClassId] = useState('');

  return (
    <div className="space-y-6">
      <div className="bg-white rounded-xl shadow-md p-6">
        <h3 className="text-lg font-semibold mb-4">Generate QR Code</h3>
        <div className="flex gap-4">
          <select
            value={classId}
            onChange={(e) => setClassId(e.target.value)}
            className="flex-1 px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
          >
            <option value="">Select Class</option>
            {classes.map((cls) => (
              <option key={cls.id} value={cls.id}>{cls.name} ({cls.code})</option>
            ))}
          </select>
          <button
            onClick={() => classId && onGenerateQR(parseInt(classId))}
            className="bg-indigo-600 text-white px-6 py-2 rounded-lg font-semibold hover:bg-indigo-700 disabled:bg-gray-400"
            disabled={!classId}
          >
            Generate QR
          </button>
        </div>
      </div>

      {qrCode && (
        <div className="bg-white rounded-xl shadow-md p-8 text-center">
          <h3 className="text-xl font-semibold mb-4">Scan to Mark Attendance</h3>
          <div className="inline-block p-6 bg-gray-50 rounded-xl">
            <img src={qrCode} alt="QR Code" className="w-64 h-64" />
          </div>
          <p className="mt-4 text-gray-600">QR code expires in 5 minutes</p>
          <p className="text-sm text-gray-500">Students scan this code to mark their attendance</p>
        </div>
      )}
    </div>
  );
}

function UsersPage({ token }) {
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    password: '',
    role: 'student'
  });

  useEffect(() => {
    loadUsers();
  }, []);

  const loadUsers = async () => {
    try {
      const response = await fetch(`${API_URL}/users`, {
        headers: { Authorization: `Bearer ${token}` }
      });
      if (response.ok) {
        const data = await response.json();
        setUsers(data || []);
      }
    } catch (error) {
      console.error('Error loading users:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreateUser = async (e) => {
    e.preventDefault();
    try {
      const response = await fetch(`${API_URL}/register`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`
        },
        body: JSON.stringify(formData)
      });

      if (response.ok) {
        alert('User created successfully!');
        setShowForm(false);
        setFormData({ name: '', email: '', password: '', role: 'student' });
        loadUsers();
      } else {
        alert('Failed to create user');
      }
    } catch (error) {
      console.error('Error creating user:', error);
      alert('Error creating user');
    }
  };

  if (loading) {
    return <div className="text-center py-12">Loading users...</div>;
  }

  return (
    <div className="space-y-6">
      <button
        onClick={() => setShowForm(!showForm)}
        className="bg-indigo-600 text-white px-6 py-3 rounded-lg font-semibold hover:bg-indigo-700 transition-colors"
      >
        {showForm ? 'Cancel' : '+ Add New User'}
      </button>

      {showForm && (
        <div className="bg-white rounded-xl shadow-md p-6">
          <h3 className="text-lg font-semibold mb-4">Create New User</h3>
          <form onSubmit={handleCreateUser} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <input
              type="text"
              placeholder="Full Name"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
              required
            />
            <input
              type="email"
              placeholder="Email"
              value={formData.email}
              onChange={(e) => setFormData({ ...formData, email: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
              required
            />
            <input
              type="password"
              placeholder="Password"
              value={formData.password}
              onChange={(e) => setFormData({ ...formData, password: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
              required
            />
            <select
              value={formData.role}
              onChange={(e) => setFormData({ ...formData, role: e.target.value })}
              className="px-4 py-2 border rounded-lg focus:ring-2 focus:ring-indigo-500"
            >
              <option value="student">Student</option>
              <option value="teacher">Teacher</option>
              <option value="admin">Admin</option>
            </select>
            <button type="submit" className="md:col-span-2 bg-indigo-600 text-white py-2 rounded-lg font-semibold hover:bg-indigo-700">
              Create User
            </button>
          </form>
        </div>
      )}

      <div className="bg-white rounded-xl shadow-md overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Name</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Email</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Role</th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Created</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-200">
            {users.map((user) => (
              <tr key={user.id} className="hover:bg-gray-50">
                <td className="px-6 py-4 whitespace-nowrap font-medium">{user.name}</td>
                <td className="px-6 py-4 whitespace-nowrap">{user.email}</td>
                <td className="px-6 py-4 whitespace-nowrap">
                  <span className={`px-3 py-1 rounded-full text-sm font-medium ${
                    user.role === 'admin' ? 'bg-purple-100 text-purple-700' :
                    user.role === 'teacher' ? 'bg-blue-100 text-blue-700' :
                    'bg-green-100 text-green-700'
                  }`}>
                    {user.role}
                  </span>
                </td>
                <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                  {new Date(user.created_at).toLocaleDateString()}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default App;
          