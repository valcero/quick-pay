package expo.modules.quickpaycore

import android.graphics.BitmapFactory
import android.util.Base64
import com.google.mlkit.vision.barcode.BarcodeScanning
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.common.InputImage
import com.quickpay.bridge.Bridge
import expo.modules.kotlin.Promise
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlin.coroutines.suspendCoroutine

/**
 * Exposes the Go core (core/bridge, built with gomobile) to JavaScript.
 *
 * QR image decoding uses ML Kit Barcode Scanning instead of the Go/gozxing
 * implementation — ML Kit is built into Google Play Services on every modern
 * Android device (no extra download), handles blur/rotation/dark-mode QRs
 * reliably, and runs fully on-device.
 */
class QuickPayCoreModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("QuickPayCore")

    Function("parseQR")     { payload: String -> Bridge.parseQR(payload) }
    Function("newDocument") { -> Bridge.newDocument() }
    Function("addProfile")  { doc: String, label: String, payload: String -> Bridge.addProfile(doc, label, payload) }
    Function("removeProfile")     { doc: String, id: String -> Bridge.removeProfile(doc, id) }
    Function("setDefaultProfile") { doc: String, id: String -> Bridge.setDefaultProfile(doc, id) }
    Function("renameProfile")     { doc: String, id: String, label: String -> Bridge.renameProfile(doc, id, label) }
    Function("generateKey")       { -> Bridge.generateKey() }
    Function("deriveKey")         { passphrase: String, salt: String -> Bridge.deriveKey(passphrase, salt) }
    Function("sealDocument")      { keyHex: String, doc: String -> Bridge.sealDocument(keyHex, doc) }
    Function("openDocument")      { keyHex: String, sealed: String -> Bridge.openDocument(keyHex, sealed) }

    /**
     * Decode the first QR code found in a base64-encoded image (JPEG / PNG / WebP).
     * Uses ML Kit on-device — no network call, works offline.
     * Returns the same upi.Parsed JSON that parseQR returns.
     */
    AsyncFunction("decodeQRImage") { imageBase64: String, promise: Promise ->
      val bytes = try {
        Base64.decode(imageBase64, Base64.DEFAULT)
      } catch (e: IllegalArgumentException) {
        promise.reject("ERR_DECODE", "Image is not valid base64: ${e.message}", e)
        return@AsyncFunction
      }

      val bitmap = BitmapFactory.decodeByteArray(bytes, 0, bytes.size)
      if (bitmap == null) {
        promise.reject("ERR_DECODE", "Image format not recognised (expected JPEG, PNG or WebP)", null)
        return@AsyncFunction
      }

      val image = InputImage.fromBitmap(bitmap, 0)
      val scanner = BarcodeScanning.getClient()

      scanner.process(image)
        .addOnSuccessListener { barcodes ->
          val qr = barcodes.firstOrNull { it.format == Barcode.FORMAT_QR_CODE }
          if (qr?.rawValue == null) {
            promise.reject(
              "ERR_NO_QR",
              "Couldn't find a QR code in that image — try a clearer screenshot where the QR is fully visible",
              null
            )
            return@addOnSuccessListener
          }
          try {
            promise.resolve(Bridge.parseQR(qr.rawValue!!))
          } catch (e: Exception) {
            promise.reject("ERR_PARSE", e.message ?: "Failed to parse QR content", e)
          }
        }
        .addOnFailureListener { e ->
          promise.reject("ERR_MLKIT", "ML Kit error: ${e.message}", e)
        }
    }
  }
}
