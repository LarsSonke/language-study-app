import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "./AuthContext";

export default function Navbar() {
  const { loggedIn, signOut } = useAuth();
  const navigate = useNavigate();

  function handleLogout() {
    signOut();
    navigate("/login");
  }

  return (
    <nav className="navbar">
      <Link to="/" className="navbar-brand">
        DE//LERNEN
      </Link>
      {loggedIn && (
        <div className="navbar-links">
          <Link to="/words">Vocabulary</Link>
          <Link to="/review">Review</Link>
          <Link to="/quiz">Quiz</Link>
          <Link to="/analyze">AI Analyzer</Link>
          <Link to="/analytics">Analytics</Link>
          <Link to="/admin/analytics">Platform Analytics</Link>
          <Link to="/dashboard">Dashboard</Link>
          <button onClick={handleLogout} className="btn-link">
            Logout
          </button>
        </div>
      )}
      {!loggedIn && (
        <div className="navbar-links">
          <Link to="/login">Login</Link>
          <Link to="/register">Register</Link>
        </div>
      )}
    </nav>
  );
}
