import { Navigate, Outlet, Route, Routes, useLocation } from "react-router";
import { AuthPage } from "../features/auth/AuthPage";
import { ChatsPage } from "../pages/ChatsPage";
import { ProfilePage } from "../pages/ProfilePage";
import { UserProfilePage } from "../pages/UserProfilePage";
import { useAuth } from "./use-auth";
import "../styles/auth.css";
import "../styles/chats.css";
import "../styles/profile.css";
import "../styles/public-user.css";

function AuthenticatedRoutes() {
  const { user, ready } = useAuth();
  const location = useLocation();
  if (!ready)
    return (
      <div className="screen-loading">
        <span className="loading-mark" />
        Загружаем ваше пространство…
      </div>
    );
  if (!user) return <Navigate to="/" replace state={{ from: location.pathname }} />;
  return <Outlet />;
}

function PublicRoutes() {
  const { user, ready } = useAuth();
  if (!ready)
    return (
      <div className="screen-loading">
        <span className="loading-mark" />
        Загружаем ваше пространство…
      </div>
    );
  if (user) return <Navigate to="/chats" replace />;
  return <Outlet />;
}

export function App() {
  return (
    <Routes>
      <Route element={<PublicRoutes />}>
        <Route path="/" element={<AuthPage />} />
        <Route path="/login" element={<Navigate to="/" replace />} />
        <Route path="/register" element={<Navigate to="/" replace />} />
      </Route>
      <Route path="/user/:nickname" element={<UserProfilePage />} />
      <Route element={<AuthenticatedRoutes />}>
        <Route path="/chats" element={<ChatsPage />} />
        <Route path="/chats/:chatId" element={<ChatsPage />} />
        <Route path="/profile" element={<ProfilePage />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
