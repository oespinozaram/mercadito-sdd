import { Navigate, Route, Routes } from 'react-router-dom'
import { AppLayout } from './components/AppLayout'
import { AdminLayout } from './features/admin/AdminLayout'
import { ZonesPage } from './features/admin/ZonesPage'
import { MetricsPage } from './features/admin/MetricsPage'
import { PromotionsPage } from './features/admin/PromotionsPage'
import { MyPromotionsPage } from './features/promotions/MyPromotionsPage'
import { RegisterShopPage } from './features/shops/RegisterShopPage'
import { ShopProfilePage } from './features/shops/ShopProfilePage'
import { ShopPromotionForm } from './features/shops/ShopPromotionForm'
import { ReportsPage } from './features/admin/ReportsPage'
import { SettingsPage } from './features/admin/SettingsPage'
import { UserDetailPage } from './features/admin/UserDetailPage'
import { UsersPage } from './features/admin/UsersPage'
import { RequireAdmin, VerifiedOnly } from './features/auth/guards'
import { ForgotPasswordPage } from './features/auth/ForgotPasswordPage'
import { LoginPage } from './features/auth/LoginPage'
import { RegisterPage } from './features/auth/RegisterPage'
import { ResetPasswordPage } from './features/auth/ResetPasswordPage'
import { VerifyEmailNoticePage } from './features/auth/VerifyEmailNotice'
import { VerifyEmailPage } from './features/auth/VerifyEmailPage'
import { ExplorePage } from './features/explore/ExplorePage'
import { EditListingPage } from './features/listings/EditListingPage'
import { ListingDetailPage } from './features/listings/ListingDetailPage'
import { MyListingsPage } from './features/listings/MyListingsPage'
import { PublishPage } from './features/listings/PublishPage'
import { ConversationPage } from './features/chat/ConversationPage'
import { InboxPage } from './features/chat/InboxPage'
import { PendingRatingsPage } from './features/ratings/PendingRatingsPage'
import { MyAccountPage } from './features/profile/MyAccountPage'
import { PublicProfilePage } from './features/profile/PublicProfilePage'

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route index element={<ExplorePage />} />
        <Route path="buscar" element={<ExplorePage />} />
        <Route path="entrar" element={<LoginPage />} />
        <Route path="registro" element={<RegisterPage />} />
        <Route path="olvide" element={<ForgotPasswordPage />} />
        <Route path="restablecer" element={<ResetPasswordPage />} />
        <Route path="verificar" element={<VerifyEmailPage />} />
        <Route path="verifica-tu-correo" element={<VerifyEmailNoticePage />} />
        <Route path="registro/tienda" element={<RegisterShopPage />} />
        <Route path="publicacion/:id" element={<ListingDetailPage />} />
        <Route element={<VerifiedOnly />}>
          <Route path="cuenta" element={<MyAccountPage />} />
          <Route path="perfil/:id" element={<PublicProfilePage />} />
          <Route path="publicar" element={<PublishPage />} />
          <Route path="mis-publicaciones" element={<MyListingsPage />} />
          <Route path="promociones" element={<MyPromotionsPage />} />
          <Route path="promociones/nueva" element={<ShopPromotionForm />} />
          <Route path="tienda/:id" element={<ShopProfilePage />} />
          <Route path="calificaciones" element={<PendingRatingsPage />} />
          <Route path="mensajes" element={<InboxPage />} />
          <Route path="mensajes/:id" element={<ConversationPage />} />
          <Route path="publicacion/:id/editar" element={<EditListingPage />} />
        </Route>
        <Route
          path="admin"
          element={
            <RequireAdmin>
              <AdminLayout />
            </RequireAdmin>
          }
        >
          <Route index element={<Navigate to="zonas" replace />} />
          <Route path="zonas" element={<ZonesPage />} />
          <Route path="usuarios" element={<UsersPage />} />
          <Route path="usuarios/:id" element={<UserDetailPage />} />
          <Route path="reportes" element={<ReportsPage />} />
          <Route path="configuracion" element={<SettingsPage />} />
          <Route path="metricas" element={<MetricsPage />} />
          <Route path="promociones" element={<PromotionsPage />} />
        </Route>
        <Route path="*" element={<p className="p-6 text-center">Página no encontrada.</p>} />
      </Route>
    </Routes>
  )
}
