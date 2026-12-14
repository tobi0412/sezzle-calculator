import { createRoot } from "react-dom/client";
import { Calculator } from "./Calculator";
import "./style.css";
const root = document.getElementById("root");
if (root) createRoot(root).render(<Calculator />);
