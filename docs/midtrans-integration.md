# Midtrans Integration for Rusunawa Payment System

Midtrans telah diintegrasikan sebagai gateway pembayaran untuk sistem Rusunawa. Berikut adalah detail implementasi dan penggunaan Midtrans dalam aplikasi.

## Konfigurasi Midtrans

Kredensial Midtrans yang digunakan:

- **Merchant ID**: G793700637
- **Client Key**: Mid-client-gPh2UPNhF5M5ZPNh
- **Server Key**: Mid-server-qEoiIqokK2OiNz-Zf7eQh1dh
- **Environment**: Sandbox (untuk pengembangan)

## Cara Menggunakan Midtrans dalam Aplikasi

### 1. Konfigurasi Environment Variables

Tambahkan environment variables berikut ke dalam sistem:

```
MIDTRANS_SERVER_KEY=Mid-server-qEoiIqokK2OiNz-Zf7eQh1dh
MIDTRANS_CLIENT_KEY=Mid-client-gPh2UPNhF5M5ZPNh
MIDTRANS_MERCHANT_ID=G793700637
MIDTRANS_ENVIRONMENT=sandbox
MIDTRANS_WEBHOOK_URL=https://your-app-domain.com/api/payment/webhook
```

### 2. Membuat Transaksi Pembayaran

Untuk membuat transaksi pembayaran melalui Midtrans, gunakan service `MidtransService` yang telah diimplementasikan:

```go
// Membuat instance service
midtransService := midtrans.NewMidtransService(midtransConfig)

// Membuat transaksi pembayaran
response, err := midtransService.CreateTransaction(payment, tenant, booking)
if err != nil {
    // Handle error
    return err
}

// Redirect URL untuk pembayaran
redirectURL := response.RedirectURL
```

### 3. Menangani Callback dari Midtrans

Ketika pembayaran selesai, Midtrans akan mengirimkan notifikasi ke webhook URL yang telah dikonfigurasi. Implementasi webhook handler:

```go
func (h *WebhookHandler) HandleMidtransCallback(ctx context.Context, req *http.Request) (*base.MessageStatusResponse, error) {
    // Baca data dari request body
    body, err := ioutil.ReadAll(req.Body)
    if err != nil {
        return nil, err
    }

    // Validasi callback dari Midtrans
    status, err := h.midtransService.ValidateCallback(body)
    if err != nil {
        return nil, err
    }

    // Ekstrak payment ID dari order ID
    var paymentID int
    fmt.Sscanf(status.OrderID, "PAY-%d-", &paymentID)

    // Update status pembayaran
    payment, err := h.paymentUsecase.GetPayment(ctx, paymentID)
    if err != nil {
        return nil, err
    }

    // Map status dari Midtrans ke status internal
    newStatus := h.midtransService.MapTransactionStatusToPaymentStatus(status.TransactionStatus)
    
    // Update status pembayaran
    err = h.paymentUsecase.UpdatePaymentStatus(ctx, paymentID, newStatus, status.StatusMessage)
    if err != nil {
        return nil, err
    }

    return &base.MessageStatusResponse{
        Status:  "success",
        Message: "Callback processed successfully",
    }, nil
}
```

### 4. Mengecek Status Pembayaran

Untuk mengecek status pembayaran yang sudah ada:

```go
status, err := midtransService.CheckTransactionStatus("PAY-123-20230609150405")
if err != nil {
    // Handle error
    return err
}

// Status pembayaran
transactionStatus := status.TransactionStatus
```

## Payment Flow

1. User memilih kamar dan membuat booking
2. Sistem membuat invoice untuk booking
3. User memilih metode pembayaran Midtrans
4. Sistem membuat transaksi Midtrans dan mendapatkan redirect URL
5. User diarahkan ke halaman pembayaran Midtrans
6. User menyelesaikan pembayaran
7. Midtrans mengirimkan notifikasi ke webhook
8. Sistem memperbarui status pembayaran berdasarkan notifikasi
9. User diarahkan kembali ke aplikasi (halaman sukses/gagal)

## Metode Pembayaran yang Didukung

- Kartu Kredit
- Transfer Bank (VA)
- GoPay
- ShopeePay
- Dan metode lain yang diaktifkan di dashboard Midtrans

## Pengujian

Untuk pengujian, gunakan kredensial Sandbox Midtrans dan kartu kredit tes:
- Nomor Kartu: 4811 1111 1111 1114
- CVV: 123
- Expired: Tanggal yang masih valid
- OTP: 112233

## Resources

- [Dokumentasi Midtrans](https://docs.midtrans.com)
- [Dashboard Midtrans](https://dashboard.midtrans.com)
- [Midtrans API Reference](https://api-docs.midtrans.com)
