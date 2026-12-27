import { useNavigate, useParams } from "react-router-dom";
import { MakeReportDesigner } from "../embed/makereport-designer";

export function DesignerPage() {
  const { templateId } = useParams();
  const navigate = useNavigate();
  return (
    <MakeReportDesigner
      templateId={templateId}
      onClose={() => navigate("/templates")}
      style={{ height: "calc(100vh - 140px)" }}
      getAuthHeaders={() => ({ Authorization: "Bearer test-token" })}
      title={{ children: "Report Designer", fw: 700, c: "grape" }}
      icon={null}
      newReportButton={{ children: "Add Report", size: "xs", color: "grape" }}
      theme={{ primaryColor: "red" }}
      styles={{
        root: {
          backgroundColor: "whitesmoke",
          padding: 0,
        },
        header: {
          color: "red",
        },
      }}
    />
  );
}
