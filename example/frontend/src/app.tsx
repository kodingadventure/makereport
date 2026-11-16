import { Route, Routes } from "react-router-dom";
import { AppLayout } from "./layout/app-layout";
import { CompaniesPage } from "./pages/companies-page";
import { CompanyDetailPage } from "./pages/company-detail-page";
import { DashboardPage } from "./pages/dashboard-page";
import { DesignerPage } from "./pages/designer-page";
import { InvoiceDetailPage } from "./pages/invoice-detail-page";
import { InvoiceEditPage } from "./pages/invoice-edit-page";
import { InvoiceNewPage } from "./pages/invoice-new-page";
import { InvoicesPage } from "./pages/invoices-page";
import { PaymentsPage } from "./pages/payments-page";
import { TemplatesPage } from "./pages/templates-page";

function App() {
  return (
    <AppLayout>
      <Routes>
        <Route path="/" element={<DashboardPage />} />
        <Route path="/companies" element={<CompaniesPage />} />
        <Route path="/companies/:id" element={<CompanyDetailPage />} />
        <Route path="/invoices" element={<InvoicesPage />} />
        <Route path="/invoices/new" element={<InvoiceNewPage />} />
        <Route path="/invoices/:id" element={<InvoiceDetailPage />} />
        <Route path="/invoices/:id/edit" element={<InvoiceEditPage />} />
        <Route path="/payments" element={<PaymentsPage />} />
        <Route path="/templates" element={<TemplatesPage />} />
        <Route path="/templates/designer" element={<DesignerPage />} />
        <Route path="/templates/designer/:templateId" element={<DesignerPage />} />
      </Routes>
    </AppLayout>
  );
}

export default App;
