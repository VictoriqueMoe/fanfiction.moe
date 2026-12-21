package moe.fanfiction.app.net

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Log
import java.io.IOException
import java.security.GeneralSecurityException
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

private const val LOG_TAG = "KeystoreSeal"
private const val KEYSTORE = "AndroidKeyStore"
private const val CIPHER = "AES/GCM/NoPadding"
private const val KEY_BITS = 256
private const val TAG_BITS = 128
private const val NONCE_BYTES = 12

class KeystoreSeal(private val alias: String) {
    fun seal(plain: ByteArray): ByteArray? = try {
        val cipher = Cipher.getInstance(CIPHER)
        cipher.init(Cipher.ENCRYPT_MODE, key())

        cipher.iv + cipher.doFinal(plain)
    } catch (e: GeneralSecurityException) {
        failed("sealed", e, null)
    } catch (e: IOException) {
        failed("sealed", e, null)
    } catch (e: RuntimeException) {
        failed("sealed", e, null)
    }

    fun open(sealed: ByteArray): ByteArray? = try {
        val cipher = Cipher.getInstance(CIPHER)
        cipher.init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(TAG_BITS, sealed, 0, NONCE_BYTES))

        cipher.doFinal(sealed, NONCE_BYTES, sealed.size - NONCE_BYTES)
    } catch (e: GeneralSecurityException) {
        failed("opened with this phone's key", e, ByteArray(0))
    } catch (e: IllegalArgumentException) {
        failed("opened with this phone's key", e, ByteArray(0))
    } catch (e: IOException) {
        failed("opened", e, null)
    } catch (e: RuntimeException) {
        failed("opened", e, null)
    }

    private fun failed(done: String, error: Exception, answer: ByteArray?): ByteArray? {
        Log.e(LOG_TAG, "the saved login could not be $done", error)

        return answer
    }

    private fun key(): SecretKey {
        val store = KeyStore.getInstance(KEYSTORE).apply { load(null) }
        val kept = store.getKey(alias, null) as? SecretKey

        if (kept != null) {
            return kept
        }

        val made = KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(KEY_BITS)
            .build()

        return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYSTORE).apply { init(made) }.generateKey()
    }
}
