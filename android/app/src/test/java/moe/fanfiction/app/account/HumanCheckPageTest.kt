package moe.fanfiction.app.account

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class HumanCheckPageTest {
    @Test
    fun `the site key reaches the check`() {
        assertTrue(humanCheckPage("0x4AAA", "dark").contains("sitekey: \"0x4AAA\""))
    }

    @Test
    fun `a check that runs out hands back an empty answer`() {
        assertTrue(humanCheckPage("0x4AAA", "light").contains("\"expired-callback\": function () { HumanCheck.token(\"\"); }"))
    }

    @Test
    fun `a site key cannot add its own script`() {
        val page = humanCheckPage("\"}); alert(1); </script><script>alert(2)</script>", "light")

        assertFalse(page.contains("</script><script>alert(2)"))
        assertTrue(page.contains("\\\"}); alert(1);"))
    }
}
