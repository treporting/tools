//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package write

const goJUnit = `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
	<testsuite name="example.org/m/a" tests="3">
		<testcase classname="example.org/m/a" name="TestOne" time="0.01"></testcase>
		<testcase classname="example.org/m/a" name="TestOne/sub" time="0.01"><failure message="sub"></failure></testcase>
		<testcase classname="example.org/m/a" name="TestTwo" time="0.01"><failure message="no"></failure></testcase>
		<testcase classname="example.org/m/a" name="TestThree" time="0.01"><skipped></skipped></testcase>
	</testsuite>
</testsuites>`

const vitestJUnit = `<?xml version="1.0" encoding="UTF-8" ?>
<testsuites name="vitest tests" tests="1">
	<testsuite name="src/app.test.ts" tests="1">
		<testcase classname="src/app.test.ts" name="App &gt; shows the rail" time="0.002"></testcase>
	</testsuite>
</testsuites>`
