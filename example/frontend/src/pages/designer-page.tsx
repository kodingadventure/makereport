import { useLocation, useNavigate, useParams } from "react-router-dom";
import { MakeReportDesigner } from "../embed/makereport-designer";

export function DesignerPage() {
  const { templateId } = useParams();
  const navigate = useNavigate();
  const { state } = useLocation();
  // Set by the Templates page, so Back returns there. Without it, Back goes to
  // the designer's own list.
  const fromTemplates = state?.from === "/templates";
  return (
    <MakeReportDesigner
      templateId={templateId}
      onClose={fromTemplates ? () => navigate("/templates") : undefined}
      onTemplateChange={(id) =>
        // `state` is carried over, so Back still knows where the user came from.
        navigate(id ? `/templates/designer/${id}` : "/templates/designer", { replace: true, state })
      }
      style={{ height: "calc(100vh - 140px)" }}
      getAuthHeaders={() => ({ Authorization: "Bearer test-token" })}
      title={{ children: "Report Designer", fw: 700, c: "violet" }}
      icon={null}
      newReportButton={{ children: "Add Report", size: "xs", color: "violet" }}
      theme={{ primaryColor: "violet" }}
      styles={{
        root: {
          backgroundColor: "whitesmoke",
          padding: 0,
        },
      }}
    />
  );
}
