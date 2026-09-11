## INV-2v4l — Only release builds claim a release version

A binary reports a release version only when the release build stamped one into it. Every other build reports itself as a development build, carrying the commit it was built from when that is known, so no development build can be mistaken for a release.
