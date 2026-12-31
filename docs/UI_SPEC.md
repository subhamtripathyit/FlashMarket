# FlashMarket — UI/UX Design Specification

## 1. Project Overview

FlashMarket is a real-time distributed auction marketplace where sellers
list products, schedule auctions, and manage their listings, while buyers
discover auctions and compete through live bidding.

The application should have a professional, commercially viable interface
that feels like a complete marketplace rather than an internal
administrative tool or a basic collection of CRUD forms.

The frontend must support the existing backend functionality while remaining
extensible for future distributed systems features.

---

## 2. Design Objectives

The interface should be:

- Modern and premium.
- Clean, intuitive, and visually consistent.
- Professional enough for a commercial marketplace.
- Responsive across desktop, tablet, and mobile devices.
- Accessible and easy to navigate.
- Optimized for real-time auction interactions.
- Modular and maintainable.
- Suitable for both buyers and sellers.

Avoid:

- Generic AI-generated dashboard aesthetics.
- Excessive gradients and glassmorphism.
- Unnecessary animations and decorative elements.
- Oversized headings that consume valuable screen space.
- Excessive use of cards within cards.
- Unnecessary badges, icons, and explanatory text.
- Fake statistics, fake products, and simulated live activity in production.
- Requiring users to manually enter database UUIDs.

The application should have its own recognizable visual identity.

---

## 3. Frontend Technology Stack

- React
- Vite
- TypeScript
- Tailwind CSS
- Lucide React for icons (recommended)
- React Router for page navigation (recommended)

Optional libraries may be introduced only when justified:

- TanStack Query for server-state management.
- React Hook Form for complex forms.
- Zod for frontend schema validation.
- Recharts for analytics when actual analytics data exists.

Preserve the existing frontend stack and avoid unnecessary dependencies.

---

## 4. Visual Identity

### Design Direction

Use a contemporary marketplace aesthetic combining:

- Premium e-commerce presentation.
- Professional seller dashboards.
- Clean typography and clear information hierarchy.
- Subtle visual feedback.
- Spacious desktop layouts.
- Compact and efficient mobile layouts.

Prioritize a light theme initially, with a dark navigation area in the
seller workspace where appropriate.

Dark mode may be introduced later using the same design tokens.

### Color Palette

| Purpose                  | Color   |
|--------------------------|---------|
| Primary brand            | #3158E8 |
| Primary hover            | #2445C7 |
| Dark navigation          | #101828 |
| Main background          | #F7F8FA |
| Card background          | #FFFFFF |
| Primary text             | #101828 |
| Secondary text           | #667085 |
| Borders                  | #E4E7EC |
| Success / active         | #16803C |
| Warning / scheduled      | #B45309 |
| Error / destructive      | #DC2626 |
| Disabled / muted         | #98A2B3 |

The primary brand color should be used mainly for important actions,
selected navigation items, links, and focus indicators.

Success, warning, and error colors must have meaningful purposes.

Do not rely on color alone to communicate auction status.

### Typography

Use Inter or an equivalent professional sans-serif font, with a
system-font fallback.

Typography hierarchy:

- Page heading: 28–32px, semibold or bold.
- Section heading: 20–24px, semibold.
- Card heading: 16–18px, semibold.
- Body text: 14–16px.
- Secondary information: 12–14px.
- Important auction prices: 24–36px, bold.

Use tabular numerals for prices, countdowns, and auction statistics.

### Layout and Spacing

Use a consistent spacing system:

- 4px
- 8px
- 12px
- 16px
- 24px
- 32px
- 48px

Use subtle borders and restrained shadows.

Recommended corner radius:

- Buttons and inputs: 8px.
- Cards and panels: 12px.
- Dialogs: 16px.

Do not make every element rounded like a pill.

---

## 5. Application Navigation

FlashMarket should have two logically distinct experiences:

1. Buyer marketplace.
2. Seller workspace.

The same authenticated account can perform both buying and selling
activities. Do not introduce separate authentication systems or mandatory
buyer/seller roles unless the backend explicitly requires them.

### Buyer Navigation — Planned

A desktop navigation bar should contain:

- FlashMarket logo.
- Explore auctions.
- Search.
- My bids.
- Watchlist.
- Notifications.
- Account menu.
- Sell button.

On mobile, use a compact header and appropriate navigation controls.

Only expose navigation destinations that are functional. Future features
must not appear as working links until implemented.

### Seller Workspace Navigation

Use a responsive layout with:

- Left sidebar.
- Top navigation bar.
- Main content area.

Suggested sidebar destinations:

- Overview.
- My Products.
- My Auctions.
- Account settings, when available.

Future destinations:

- Notifications.
- Analytics.
- Sales history.

The seller should be able to return to the marketplace once that experience
is available.

On mobile, replace the desktop sidebar with an accessible navigation drawer.

---

## 6. Page Structure

### Current Development Pages

- Sign in.
- Create account.
- Seller overview.
- My products.
- Create product.
- Product details.
- My auctions.
- Create auction.
- Auction details and management.
- Account menu and sign out.

### Future Pages

- Marketplace homepage.
- Explore auctions.
- Public auction detail page.
- Live bidding room.
- Watchlist.
- My bids.
- Auction results.
- Notifications.
- Seller analytics.
- Transaction history.
- Admin dashboard.

Future pages must be implemented when their required backend features
become available.

Do not fabricate backend functionality purely to populate the frontend.

---

## 7. Authentication Pages

### Sign In

Design a focused and professional authentication screen.

Include:

- FlashMarket branding.
- Email field.
- Password field.
- Show/hide password control.
- Sign-in button.
- Link to create an account.
- Loading state.
- Clear authentication error messages.

Desktop may use a two-column layout:

- Left: brand presentation with a restrained auction-related visual.
- Right: authentication form.

Mobile should use a single-column layout.

### Registration

Include:

- Email.
- Password.
- Password visibility control.
- Password requirements.
- Create account button.
- Link to sign in.

Preserve the existing backend password requirements.

Do not introduce social authentication, password recovery, or email
verification unless those capabilities are supported by the backend.

Successful authentication should take the user to the appropriate
authenticated workspace.

Avoid displaying a sign-in error when the application is still checking
whether an existing session is valid.

---

## 8. Seller Overview Dashboard

The seller overview should provide a clear summary of the seller's
marketplace activity and direct access to important actions.

### Header

- Page title: Seller Overview.
- Primary action: Create Product.
- Secondary action: Create Auction.

### Summary Cards

Display when the corresponding data is available:

- Total products.
- Draft auctions.
- Scheduled auctions.
- Active auctions.

Future metrics:

- Completed auctions.
- Total bids received.
- Revenue or settlement totals.

Do not estimate or hardcode these metrics.

If the required list or aggregate APIs do not exist, implement the remaining
dashboard sections and identify the missing APIs.

### Recent Auctions

Display a table or responsive list containing:

- Product title.
- Auction status.
- Starting price.
- Start time.
- End time.
- Manage action.

The seller should open an auction by clicking its title or Manage action.

### Empty State

For a new seller without products:

"Create your first product"

Provide a clear button that opens the product creation page.

For a seller without auctions:

"Schedule your first auction"

Provide a Create Auction action.

---

## 9. My Products Page

Replace the current manual Product ID workflow with a proper product
management experience.

### Header

- Page title: My Products.
- Create Product button.
- Search or filtering controls when supported.

### Product Collection

Display products in a responsive grid or table.

Each product should show:

- Product image, if available.
- Product title.
- Short description.
- View details action.
- Create auction action.

Future actions may include:

- Edit product.
- Archive product.
- View associated auctions.

Do not display actions that the backend cannot perform.

Product IDs should remain internal identifiers. They should not be required
for ordinary navigation.

If useful for development, IDs may appear in a secondary details section
with a copy button.

### Product Creation

Provide a dedicated page or accessible dialog containing:

- Product title.
- Description.
- Character limits.
- Validation feedback.
- Save Product button.
- Cancel button.

Images, categories, and product condition fields may be introduced when
the corresponding backend model supports them.

After a successful save:

- Display success feedback.
- Navigate to the saved product or return to My Products.
- Offer the action to create an auction for that product.

### Product Images

Use actual product images when available.

For products without images, use a neutral image placeholder with a
package icon.

Do not associate unrelated stock images with actual seller listings.

Image upload and object storage are separate future features.

---

## 10. My Auctions Page

Create a dedicated seller auction management page.

### Header

- Page title: My Auctions.
- Create Auction button.

### Status Filters

- All.
- Draft.
- Scheduled.
- Active.

Future filters:

- Closed.
- Sold.
- Unsold.
- Cancelled.

Only expose statuses supported by the current backend.

### Auction Cards or Table

Each auction should contain:

- Associated product title.
- Status badge.
- Starting price, if configured.
- Scheduled starting time.
- Scheduled closing time.
- Manage auction action.

Future fields:

- Current highest bid.
- Number of bids.
- Time remaining.
- Final result.

Use compact, readable status labels.

| Status    | Color   |
|-----------|---------|
| Draft     | Neutral |
| Scheduled | Amber   |
| Active    | Green   |
| Closed    | Neutral |
| Sold      | Green   |
| Unsold    | Gray    |
| Cancelled | Red     |

Status must come from the backend.

Never use the browser clock alone to change an auction's authoritative
status.

---

## 11. Create Auction Experience

The auction creation process should be guided rather than requiring
the seller to copy and paste product IDs.

Use a three-step workflow.

### Step 1: Select Product

Show products belonging to the authenticated seller.

The seller selects an existing product or creates a new one.

When creating an auction from the product details page, preselect that
product.

Store the selected product ID internally.

### Step 2: Configure Auction

Include:

- Starting price.
- Currency supported by the backend.
- Auction start date.
- Auction start time.
- Auction end date.
- Auction end time.
- User's displayed timezone.

Future fields, when implemented:

- Minimum bid increment.
- Reserve price.
- Auction extensions.
- Other auction rules.

Keep the currently implemented currency and validation rules.

Confirm the backend requirements before introducing new fields.

The frontend should correctly convert decimal monetary values into integer
minor units, and local date/time inputs into absolute timestamps.

Client validation improves usability, but backend validation remains
authoritative.

### Step 3: Review and Publish

Show a review summary containing:

- Selected product.
- Starting price and currency.
- Start date and time.
- End date and time.
- Auction duration.
- Current status.

Available actions:

- Back.
- Save draft.
- Publish auction.

Preserve the existing draft creation, terms-saving, and publication
operations.

Publishing must require a clear confirmation because the auction's terms
become locked.

Replace the browser's native window.confirm dialog with a properly designed
accessible confirmation dialog.

Do not publish an auction containing unsaved edits.

If publication cannot be confirmed because of a network failure, reload the
auction to determine its actual server state before encouraging the seller
to submit again.

---

## 12. Seller Auction Details Page

This page is the main management interface for an individual auction.

### Desktop Layout

Use two columns where suitable.

Left column:

- Product information.
- Product image, when available.
- Product description.
- Auction terms.

Right column:

- Auction status.
- Starting price.
- Start and end times.
- Edit terms or Publish actions, when permitted.

### Draft Auction

Allow the seller to:

- Edit and save permitted terms.
- Review saved terms.
- Publish the auction.

Clearly distinguish unsaved changes from persisted data.

### Scheduled Auction

Display:

- Scheduled status.
- Starting price.
- Start and end times.
- Time until the auction starts.
- Read-only terms.

Use the existing polling mechanism to confirm activation from the backend.

The countdown is a presentation feature only.

### Active Auction

Display:

- Active status returned by the backend.
- Locked auction terms.
- Closing time.

Future functionality:

- Current highest bid.
- Live bid history.
- Buyer participation.
- Auction activity.

Do not display fake bidding statistics while the bidding engine is
unimplemented.

---

## 13. Marketplace Homepage — Future

When public auction browsing is implemented, create a visually polished
marketplace homepage.

### Hero Section

Use a restrained hero introducing the marketplace.

Suggested headline:

"Discover. Bid. Win."

Primary action: Explore Auctions.

Secondary action: Start Selling.

Use realistic product imagery appropriate to the marketplace, with suitable
usage rights. Avoid oversized heroes that push the actual auctions far
below the fold.

### Marketplace Sections

When backed by real data, include:

- Live auctions.
- Ending soon.
- Upcoming auctions.
- Recently listed auctions.
- Product categories.

Each section should provide relevant auctions, not decorative filler.

---

## 14. Marketplace Explore Page — Future

Provide a product-oriented auction discovery experience.

### Search and Filtering

Support available backend filters:

- Product search.
- Categories.
- Auction status.
- Price range.
- Ending soon.
- Recently listed.

Use a filter sidebar on desktop and filter drawer on mobile.

### Auction Cards

Each public auction card should contain:

- Product image.
- Product title.
- Auction status.
- Current bid or starting price, accurately labelled.
- Countdown, when appropriate.
- Number of bids, when available.
- View Auction action.

Optional:

- Watchlist control, when supported.

Use a responsive grid:

- Desktop: 3–4 columns.
- Tablet: 2–3 columns.
- Mobile: 1–2 columns, depending on available width.

An auction card should open the public auction details page.

---

## 15. Public Auction Details and Live Bidding Room — Future

This is the most important buyer-facing interface of FlashMarket.

It must prioritize the bidding experience and make the current auction
state immediately understandable.

### Desktop Layout

Left section:

- Large product image gallery.
- Product title.
- Description.
- Seller information, when available.
- Product condition and details.

Right section:

- Auction status.
- Current highest bid.
- Minimum acceptable next bid.
- Time remaining.
- Bid amount input.
- Place Bid button.
- Bid feedback.
- Recent bid history.

Example layout:

┌───────────────────────────────────┬──────────────────────────┐
│                                   │ Live Auction             │
│       Product Image Gallery       │                          │
│                                   │ Current bid              │
│                                   │ $450.00                  │
│                                   │                          │
│                                   │ Ends in: 02h 14m 32s     │
├───────────────────────────────────┤                          │
│ Product Title                     │ Your bid                 │
│                                   │ [ $460.00             ]  │
│ Product Description               │ [     Place Bid       ]  │
│                                   │                          │
│ Seller Information                │ Recent Bids              │
│                                   │ Buyer B   $450.00        │
│                                   │ Buyer A   $440.00        │
└───────────────────────────────────┴──────────────────────────┘

This wireframe illustrates the intended layout. Its data is not actual
marketplace data.

### Live Updates

When WebSockets are implemented:

- Update the current highest bid without refreshing the page.
- Update bid history.
- Notify users when they are outbid.
- Indicate connection loss or delayed updates.
- Reconnect and synchronize with the authoritative auction state.
- Ignore stale or duplicated events where appropriate.

Use subtle transitions when the price changes.

Do not use distracting animations during competitive bidding.

### Bid Submission

The bidding form must:

- Clearly indicate currency and minimum bid requirements.
- Prevent accidental double submission while a request is pending.
- Preserve the idempotency key for retries of the same submission.
- Display authoritative backend rejection reasons.
- Confirm bid acceptance only after the backend confirms the result.
- Never optimistically represent an unconfirmed bid as accepted.

Potential UI states:

- Submitting.
- Bid accepted.
- Bid rejected.
- Outbid.
- Currently leading.
- Connection interrupted.
- Auction ended.
- Result pending.

The frontend must not determine whether a bid wins.

The backend remains authoritative for validation, ordering, deadlines,
accepted bids, and winner determination.

### Mobile Experience

Display auction information in a single column.

An optional sticky bidding panel may contain:

- Current bid.
- Time remaining.
- Place Bid action.

Ensure that the panel does not obscure important content or prevent
accessibility.

---

## 16. Reusable UI Components

Create reusable components where appropriate.

Suggested components:

### Layout

- AppShell
- Navbar
- Sidebar
- MobileNavigation
- PageHeader
- Breadcrumbs

### Inputs and Actions

- Button
- Input
- Textarea
- Select
- DateTimeInput
- SearchInput
- ConfirmationDialog
- DropdownMenu

### Marketplace

- ProductCard
- AuctionCard
- AuctionStatusBadge
- ProductImagePlaceholder
- PriceDisplay
- AuctionCountdown
- BidHistory
- ConnectionStatus

### Feedback

- Toast
- Alert
- EmptyState
- LoadingSpinner
- Skeleton
- ErrorState
- Pagination

Introduce components as needed rather than scaffolding unused abstractions.

---

## 17. Loading, Error and Empty States

Every page that retrieves data must handle:

### Loading

- Use skeletons for lists, cards, and content.
- Preserve layout stability where possible.
- Disable relevant submission buttons while requests are pending.

### Errors

- Display readable error messages.
- Provide retry actions when appropriate.
- Preserve recoverable form inputs.
- Avoid exposing stack traces or raw database errors.

### Empty States

- Explain why no content is displayed.
- Provide a meaningful next action.

### Success

- Use concise success notifications.
- Show persisted data returned by the backend.
- Do not display redundant success messages throughout the interface.

Network failures must not make old information appear newly confirmed.

---

## 18. Accessibility

The application should target WCAG 2.2 AA accessibility principles.

Requirements:

- Keyboard-accessible controls.
- Visible focus indicators.
- Proper form labels.
- Accessible dialogs and focus management.
- Sufficient text contrast.
- Semantic headings and navigation.
- Appropriate alternative text for meaningful images.
- Touch-friendly controls on mobile.
- Reduced-motion support.
- Screen-reader-friendly form errors and status feedback.

Avoid announcing every countdown tick to screen readers.

Communicate important auction changes without overwhelming users.

---

## 19. Responsive Design

Design for:

| Device  | Layout                              |
|---------|-------------------------------------|
| Mobile  | Single column, collapsible nav      |
| Tablet  | Adaptable layout and limited columns|
| Desktop | Sidebar and full content workspace  |

Test at minimum:

- 390px mobile viewport.
- 768px tablet viewport.
- 1440px desktop viewport.

Avoid horizontal scrolling, clipped dialogs, overflowing UUIDs, and buttons
that become inaccessible at smaller viewport sizes.

---

## 20. Backend Integration Rules

The UI must use real backend functionality.

Do not:

- Replace PostgreSQL persistence with localStorage.
- Introduce fake authentication.
- Store authentication credentials in the frontend.
- Bypass server-side authorization.
- Expose private auctions to other users.
- Invent successful API responses.
- Implement auction correctness using frontend state.

Continue using the existing session-cookie mechanism and API configuration
unless a separately approved architectural change replaces them.

Before implementing the redesigned UI, inspect the current backend API
contracts.

The existing repository may only support retrieving products and auctions
by individual IDs.

To eliminate manual ID-based navigation, the frontend may require new
authenticated collection endpoints, such as:

- GET /products
- GET /auctions

These are proposed endpoints, not assumed existing functionality.

If required endpoints are absent, document the API gap and propose the
smallest necessary backend addition for approval.

Any new listing endpoint must enforce ownership and authorization.

---

## 21. Suggested Frontend Structure

Adapt this structure to the existing project conventions.

frontend/
└── src/
    ├── components/
    │   ├── ui/
    │   ├── layout/
    │   ├── products/
    │   └── auctions/
    ├── pages/
    │   ├── auth/
    │   ├── seller/
    │   └── marketplace/
    ├── features/
    │   ├── auth/
    │   ├── products/
    │   └── auctions/
    ├── hooks/
    ├── lib/
    ├── services/
    ├── types/
    ├── styles/
    ├── App.tsx
    └── main.tsx

Avoid duplicating responsibilities between components, features, and services.

Keep API communication, shared types, authentication state, and business
presentation logically organized.

Do not rewrite working backend modules solely to match this frontend
directory proposal.

---

## 22. UI Implementation Roadmap

### Phase 1 — Foundation

- Establish design tokens and global styles.
- Create reusable UI primitives.
- Introduce page routing.
- Redesign authentication pages.
- Implement seller application layout.
- Preserve existing authentication behavior.

### Phase 2 — Seller Product Management

- Create product management page.
- Create dedicated product form.
- Display saved products.
- Implement product details navigation.
- Remove manual Product ID handling from normal workflows.

Resolve missing collection APIs before claiming these features work.

### Phase 3 — Seller Auction Management

- Create My Auctions page.
- Implement product selection.
- Redesign draft configuration.
- Implement review and publication confirmation.
- Create auction management page.
- Preserve automatic activation and locked terms.
- Remove manual Auction ID handling from normal workflows.

### Phase 4 — Public Marketplace

Implement once the public browsing backend exists:

- Marketplace homepage.
- Search.
- Auction listings.
- Public auction details.
- Responsive product cards.

### Phase 5 — Live Bidding

Implement alongside the transactional bidding and real-time backend:

- Place bid form.
- Current highest bid.
- Live countdown.
- Bid history.
- WebSocket updates.
- Reconnection and resynchronization.
- Auction result presentation.

### Phase 6 — Extended Marketplace

When supported:

- Watchlist.
- Notifications.
- Buyer dashboard.
- Seller analytics.
- Transaction history.
- Payment-related interfaces.
- Dark mode.

Do not attempt to implement all phases in a single change.

---

## 23. Acceptance Criteria

The UI redesign is successful when:

- FlashMarket has a distinct, professional visual identity.
- The existing authentication flow continues to work.
- Users can navigate between implemented pages.
- Sellers can create products and auctions without manually entering UUIDs,
  once the required listing APIs are available.
- Auction terms can be saved, reviewed, and published correctly.
- Published terms remain locked.
- Scheduled-to-active transitions reflect actual backend state.
- Loading, errors, and empty states are handled correctly.
- Responsive layouts function on mobile, tablet, and desktop.
- Existing backend behavior remains compatible.
- No unavailable functionality is falsely presented as operational.
- TypeScript checks and production builds pass.
- Existing relevant backend tests continue to pass.
- Meaningful user-flow tests are added for redesigned functionality.

---

## 24. Instructions for Codex

Before implementation:

1. Read AGENTS.md, README.md, HANDOFF.md, this specification, and the
   available architecture documentation.
2. Inspect the current frontend, backend endpoints, and API contracts.
3. Identify which UI requirements are supported by existing functionality.
4. Identify missing backend APIs and architectural dependencies.
5. Present a phased implementation plan showing which files will change.
6. Explain any proposed new dependencies or backend changes.

During implementation:

- Preserve working functionality.
- Follow the design system consistently.
- Build the currently supported seller experience first.
- Keep changes modular and reviewable.
- Reuse existing validated business logic where possible.
- Obtain approval before expanding backend scope or making significant
  architectural changes.
- Never introduce Redis, NATS, WebSockets, or other infrastructure merely
  to populate the UI.

After implementation:

- Run relevant frontend and backend checks.
- Inspect the interface at desktop and mobile sizes where possible.
- Test functional interactions, not just visual rendering.
- Report completed functionality.
- Report missing dependencies and unverified behavior.
- Identify deviations from this UI specification.

The objective is to deliver a polished, functional marketplace experience
that evolves alongside FlashMarket's actual backend architecture.
