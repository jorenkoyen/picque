import {UploadForm} from "./components/UploadForm";
import {Gallery} from "./components/Gallery";
import { HashRouter, Routes, Route, NavLink } from "react-router-dom";


export function App() {
  return (
    <HashRouter>
      <div className="app-container">
        <header>
          <h1>Picque 📸</h1>
          <div className="flex-grow"></div>
          <nav>
            <NavLink
              to="/"
              className={({ isActive }) => isActive ? "active" : ""}
            >
              Upload
            </NavLink>
            <NavLink
              to="/gallery"
              className={({ isActive }) => isActive ? "active" : ""}
            >
              Gallery
            </NavLink>
          </nav>
        </header>

        <main>
          <Routes>
            <Route path="/" element={<UploadForm />} />
            <Route path="/gallery" element={<Gallery />} />
          </Routes>
        </main>

        <footer>
          <p>Share your memories effortlessly!</p>
        </footer>
      </div>
    </HashRouter>
  );
}
