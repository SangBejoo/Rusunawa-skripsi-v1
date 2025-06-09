# Midtrans Payment Fallback System

## Overview

This document explains the fallback payment system implemented for the Rusunawa application. The system provides static payment links when the Midtrans API is unavailable or returns an error.

## Fallback Payment Links

The system provides different payment links based on the tenant type, gender, and room classification:

| Tenant Type | Gender | Rental Type | Payment Link |
|-------------|--------|-------------|--------------|
| Mahasiswa   | Female | Harian      | https://app.midtrans.com/payment-links/INV-HRS-2 |
| Mahasiswa   | Female | Bulanan     | https://app.midtrans.com/payment-links/INV-BLS-2 |
| Mahasiswa   | Male   | Harian      | https://app.midtrans.com/payment-links/INV-HRS-1 |
| Mahasiswa   | Male   | Bulanan     | https://app.midtrans.com/payment-links/INV-BLS-1 |
| Non-Mahasiswa | Any  | Bulanan     | https://app.midtrans.com/payment-links/INV-BLU-1 |
| Non-Mahasiswa | Any  | Harian      | https://app.midtrans.com/payment-links/INV-HRU-1 |
| Ruang Rapat | N/A    | Any         | https://app.midtrans.com/payment-links/INV-HRR-1 |

## Implementation Details

1. The system first attempts to create a payment through the Midtrans API.
2. If the API returns a 404 error, the system falls back to using static payment links.
3. The appropriate payment link is selected based on:
   - Tenant type (mahasiswa or non-mahasiswa)
   - Tenant gender (for mahasiswa)
   - Room classification (regular room or meeting room)
   - Rental duration (harian or bulanan)

## How It Works

1. When a tenant initiates a payment, the system first tries to create a transaction via the Midtrans API.
2. If the Midtrans API is unreachable or returns a 404 error, the system determines the appropriate fallback payment link.
3. The payment record is updated with the fallback payment link and marked with a note indicating that a fallback link was used.
4. The user is redirected to the fallback payment link to complete the payment.

## Maintenance

The fallback payment links should be updated periodically to ensure they remain valid. If Midtrans updates their payment link format or if the payment requirements change, the fallback links in the `DefaultFallbackLinks` function should be updated accordingly.

## Limitations

1. The fallback system doesn't support dynamic pricing - each category has a fixed payment link.
2. Payments made through fallback links may require manual reconciliation in the system.
3. The system assumes certain tenant types and room classifications; if these change, the fallback logic needs to be updated.

## Future Improvements

1. Implement a more robust error detection system to better identify when to use fallback links.
2. Add a mechanism to periodically validate the fallback links to ensure they are still active.
3. Implement a notification system to alert administrators when fallback links are being used frequently, indicating potential issues with the Midtrans integration.
