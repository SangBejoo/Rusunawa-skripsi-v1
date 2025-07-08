# Arsitektur Sistem Analytics Rusunawa PNJ (ACTUAL IMPLEMENTATION)

## 1. Lapisan Presentasi (Presentation Layer)

Lapisan presentasi analytics dibangun menggunakan ReactJS dengan Chakra UI untuk menciptakan comprehensive analytics dashboard dengan multi-tab interface dan advanced visualization capabilities. Analytics page menggunakan AdminLayout wrapper dengan VStack spacing dan responsive SimpleGrid layout untuk organized metric display. Interface components meliputi MetricCard components dengan trend indicators, colorScheme theming (green, blue, purple, teal, cyan, orange), dan conditional badge display untuk warning states. Dashboard menggunakan Tabs component dengan TabList navigation (Ringkasan Bulanan, Detail Harian, Kesehatan Sistem) dan TabPanels untuk organized content presentation.

Analytics visualization menggunakan Recharts library melalui RevenueBreakdown component untuk PieChart payment method analysis dengan custom colors dan responsive container. AnalyticsSummary component menyediakan consolidated performance reports dengan statistical data presentation. MetricCard components dilengkapi dengan trend calculation display (monthlyGrowth, bookingsGrowth), icon integration menggunakan react-icons (FiDollarSign, FiCalendar, FiUsers, FiHome, FiCheckCircle, FiClock), dan tooltip functionality untuk detailed metric descriptions.

Loading states menggunakan Skeleton components untuk smooth user experience, error handling dengan Alert components dan conditional rendering untuk graceful error display. Interface dilengkapi dengan period filtering Select component (7d, 30d, 90d, 1y) dan export functionality menggunakan Menu component dengan multiple export options (CSV, Excel, PDF, Comprehensive Report). Progress bars untuk room utilization dan payment verification rates menggunakan Progress component dengan calculated percentage values.

## 2. Lapisan Aplikasi (Application Layer)

Lapisan aplikasi menggunakan Golang backend dengan multiple API endpoints untuk comprehensive analytics data aggregation. AnalyticsService melakukan parallel API calls melalui Promise.all() untuk efficient data fetching dari getOverallMetrics(), getDailyAnalytics(), getMonthlyAnalytics(), dan getRevenueByMethod() endpoints. Backend aggregation melakukan complex calculations untuk derived metrics seperti month-over-month growth percentage, booking conversion rates, payment verification rates, dan occupancy rate calculations.

getDashboardAnalytics() function mengkombinasikan multiple data sources untuk comprehensive dashboard view dengan error handling dan fallback data provision. Service layer melakukan additional calculations seperti:
- Monthly growth: ((currentRevenue - lastRevenue) / lastRevenue * 100)
- Booking growth: ((currentBookings - lastBookings) / lastBookings * 100)
- Daily average: currentRevenue / days in month
- Revenue per room: totalRevenue / totalRooms
- Occupancy rate: ((totalRooms - availableRooms) / totalRooms * 100)

Export functionality menggunakan client-side processing untuk CSV/Excel generation dengan comprehensive data formatting, KPI analysis, monthly trends comparison, payment method breakdown, performance recommendations, dan automated status assessments. Export service menggunakan Blob creation, URL.createObjectURL(), dan automatic download triggering untuk seamless file export experience.

## 3. Lapisan Data (Data Layer)

Database PostgreSQL menyediakan analytics data melalui multiple specialized endpoints dengan optimized queries untuk different time periods dan aggregation levels. Analytics queries melakukan complex JOIN operations antara tenants, rooms, bookings, payments, dan documents tables untuk comprehensive data aggregation. Database operations menggunakan:

- Overall metrics: COUNT, SUM, AVG aggregations untuk total revenue, bookings, rooms, payments
- Daily analytics: DATE filtering dengan daily aggregations untuk trend analysis
- Monthly analytics: MONTH/YEAR filtering dengan monthly aggregations untuk growth calculations
- Revenue by method: GROUP BY payment_method dengan SUM dan COUNT operations

Query optimization menggunakan existing indexes pada created_at, updated_at, payment_method, booking_status, dan payment_status untuk efficient analytics loading. Database aggregation melakukan temporal filtering, status-based filtering, dan cross-table joins untuk comprehensive metric calculation.

## Algoritma Analytics Data Flow

Analytics loading process melakukan fetchAnalytics() function yang execute multiple API calls in parallel untuk efficient data aggregation. Data transformation melakukan:

1. **Parallel Data Fetching**: Promise.all() execution untuk simultaneous API calls
2. **Error Handling**: Individual endpoint error tracking dengan fallback data provision
3. **Derived Calculations**: Client-side calculations untuk growth percentages, averages, dan ratios
4. **Data Formatting**: Indonesian currency formatting, percentage calculations, dan localized date formatting
5. **State Management**: React useState untuk loading, error, dan data states dengan conditional rendering

Frontend data processing menggunakan JavaScript operations untuk:
- Revenue calculations: array.reduce() untuk total revenue summation
- Percentage calculations: mathematical operations untuk growth trends
- Statistical analysis: array operations untuk averages dan distributions
- Data transformation: mapping API responses ke component-expected formats

Export functionality melakukan comprehensive data processing dengan:
- **CSV Generation**: Array.join() operations untuk structured CSV creation
- **Data Aggregation**: Multiple data source combination untuk comprehensive reports
- **KPI Analysis**: Automated threshold comparisons untuk performance assessments
- **Recommendation Engine**: Conditional logic untuk automated recommendations
- **File Creation**: Blob creation dengan appropriate MIME types untuk different formats

Analytics rendering menggunakan conditional rendering untuk loading states, error boundaries untuk graceful error handling, responsive grid layouts yang adapt berdasarkan screen size, dan real-time data refreshing capabilities. Data visualization melakukan trend analysis, comparative analytics, dan performance monitoring untuk comprehensive business intelligence dengan actual financial data, booking patterns, occupancy trends, dan payment method analysis, menjadikan analytics system yang powerful untuk strategic decision making dalam operasional Rusunawa dengan real-time insights dan comprehensive reporting capabilities.

## Export System Architecture

Export system menggunakan client-side processing untuk multiple format generation dengan comprehensive data analysis. Export functionality meliputi:

### CSV Export
- Structured data formatting dengan header sections
- Comprehensive metric inclusion (overall, daily, monthly, revenue breakdown)
- Trends analysis dengan growth calculations
- KPI assessment dengan target comparisons
- Automated recommendations berdasarkan performance thresholds

### Excel Export (Simplified)
- CSV format dengan Excel MIME type untuk basic Excel compatibility
- Structured data organization untuk spreadsheet analysis
- Formatted numbers dan currency values

### PDF Export
- Client-side PDF generation untuk professional reports
- Formatted layouts dengan charts dan tables
- Comprehensive data presentation untuk stakeholder reporting

### Comprehensive Report
- Advanced analytics dengan multi-dimensional data analysis
- Monthly trends comparison dengan 6-month historical data
- Payment method performance analysis
- KPI dashboard dengan automated status assessments
- Strategic recommendations berdasarkan performance metrics
- Data point tracking untuk report completeness verification

Export system menggunakan automated file naming dengan timestamp, URL creation untuk download links, dan cleanup operations untuk memory management, providing seamless export experience untuk comprehensive business reporting dan analysis.
