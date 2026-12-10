package skills

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderStampsVersionAndMarker(t *testing.T) {
	out := string(Core().Render("v0.2.1"))
	if !strings.Contains(out, "\n  version: \"0.2.1\"\n") {
		t.Errorf("version not stamped:\n%s", out[:400])
	}
	head, body, ok := splitFrontmatter([]byte(out))
	if !ok {
		t.Fatal("frontmatter not found")
	}
	if !strings.HasPrefix(string(body), Marker("0.2.1")+"\n") {
		t.Errorf("marker not first body line: %q", string(body[:120]))
	}
	if !strings.Contains(string(head), "name: particulars") {
		t.Error("frontmatter lost")
	}
	if !HasMarker([]byte(out)) || HasMarker(Core().Raw()) {
		t.Error("HasMarker wrong")
	}
	if NormaliseVersion("") != "dev" || NormaliseVersion("v1.2.3") != "1.2.3" {
		t.Error("NormaliseVersion")
	}
}

func TestBodyEqualMasksVersions(t *testing.T) {
	a, b := Core().Render("0.2.1"), Core().Render("0.3.0-5-gabc")
	if bytes.Equal(a, b) {
		t.Fatal("renders should differ by version")
	}
	if !BodyEqual(a, b) {
		t.Error("BodyEqual should ignore version")
	}
	if !BodyEqual(a, Core().Raw()) {
		t.Error("rendered body must equal the committed file apart from version/marker")
	}
	changed := bytes.Replace(b, []byte("## The loop"), []byte("## The loop!"), 1)
	if BodyEqual(a, changed) {
		t.Error("real body change must be detected")
	}
}

func TestRenderIdempotent(t *testing.T) {
	once := Core().Render("1.0.0")
	// Rendering output that already has a marker must not double it.
	twice := (&Skill{Name: CoreName, raw: once}).Render("1.0.0")
	if !bytes.Equal(once, twice) {
		t.Errorf("not idempotent:\n%s\n---\n%s", once[:300], twice[:300])
	}
}

func TestCRLFInputIsNormalised(t *testing.T) {
	crlf := bytes.ReplaceAll(Core().Render("1.0.0"), []byte("\n"), []byte("\r\n"))
	if !HasMarker(crlf) {
		t.Error("HasMarker should tolerate CRLF")
	}
	if !BodyEqual(crlf, Core().Render("2.0.0")) {
		t.Error("BodyEqual should tolerate CRLF")
	}
	out := (&Skill{Name: CoreName, raw: crlf}).Render("3.0.0")
	if bytes.Contains(out, []byte("\r")) || !bytes.Contains(out, []byte("version: \"3.0.0\"")) {
		t.Errorf("CRLF embed should render as LF with stamp:\n%s", out[:200])
	}
}

func TestCursorRule(t *testing.T) {
	out := string(Core().RenderCursorRule("1.2.3"))
	want := "---\ndescription: \"" + Core().Description() + "\"\nalwaysApply: false\n---\n<!-- installed by particulars 1.2.3; regenerate with: particulars skill install --harness cursor -->\n\nYou are the author of a knowledge base"
	if !strings.HasPrefix(out, want) {
		t.Errorf("cursor rule shape:\n%s", out[:300])
	}
	if Core().Description() == "" || strings.Contains(Core().Description(), "\n") {
		t.Errorf("description: %q", Core().Description())
	}
	if !HasMarker([]byte(out)) || !BodyEqual([]byte(out), Core().RenderCursorRule("9.9.9")) {
		t.Error("marker/mask for cursor variant")
	}
	if strings.Contains(out, "name: particulars") {
		t.Error("skill frontmatter leaked into cursor rule")
	}
}

func TestAgentsSectionAndSplice(t *testing.T) {
	sec := RenderAgentsSection("1.0.0")
	s := string(sec)
	if !strings.HasPrefix(s, SectionStart("1.0.0")+"\n## particulars — capturing knowledge\n") || !strings.HasSuffix(s, "\n"+SectionEnd+"\n") {
		t.Fatalf("section shape:\n%s ... %s", s[:200], s[len(s)-80:])
	}
	if !strings.Contains(s, "\n### The loop\n") || strings.Contains(s, "\n## The loop\n") {
		t.Error("headings not demoted")
	}
	// A '#' inside the fenced diagram must not be touched.
	if !strings.Contains(s, "particulars particular resolve \"X\" --json        # does X exist?") {
		t.Error("fenced content altered")
	}
	// Create.
	out, err := SpliceSection(nil, sec)
	if err != nil || string(out) != s {
		t.Errorf("create: %v", err)
	}
	// Append after user content.
	user := "# My project\n\nBuild with make.\n"
	out, err = SpliceSection([]byte(user), sec)
	if err != nil || !strings.HasPrefix(string(out), user+"\n"+SectionStart("1.0.0")) {
		t.Errorf("append:\n%s", out)
	}
	// Replace in place, surroundings byte-identical.
	above, below := "# Above\n\nkeep me\n\n", "\n# Below\n\nand me\n"
	file := above + string(RenderAgentsSection("0.1.0")) + below
	out, err = SpliceSection([]byte(file), RenderAgentsSection("2.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), above) || !strings.HasSuffix(string(out), below) || !strings.Contains(string(out), "installed by particulars 2.0.0") || strings.Contains(string(out), "0.1.0") {
		t.Errorf("replace:\n%s", out)
	}
	start, end, ok, broken := FindSection(out)
	if !ok || broken || string(out[start:end]) != string(RenderAgentsSection("2.0.0")) {
		t.Error("FindSection bounds")
	}
	if !BodyEqual(out[start:end], sec) {
		t.Error("sections from different versions should be body-equal")
	}
	// Broken markers.
	brokenFile := above + SectionStart("1.0.0") + "\nhalf\n"
	if _, err := SpliceSection([]byte(brokenFile), sec); err == nil {
		t.Error("broken section should be refused")
	}
	if _, _, _, b := FindSection([]byte(brokenFile)); !b {
		t.Error("FindSection should flag broken")
	}
}

func TestSkillTeachesBasis(t *testing.T) {
	body := string(Core().Raw())
	for _, want := range []string{"--basis <id>", "recall", "rule of thumb", "qualification", "stay\n  `unsynthesised`", "never switch to `held`"} {
		if !strings.Contains(body, want) {
			t.Errorf("skill should teach %q", want)
		}
	}
}

func TestSetShape(t *testing.T) {
	if got := strings.Join(Names(), ","); got != "particulars,particulars-reconcile" {
		t.Fatalf("set order: %s", got)
	}
	for _, sk := range Set() {
		if sk.FrontmatterName() != sk.Name {
			t.Errorf("%s: frontmatter name %q differs from its directory", sk.Name, sk.FrontmatterName())
		}
		if sk.Description() == "" || strings.Contains(sk.Description(), "\n") {
			t.Errorf("%s: description %q", sk.Name, sk.Description())
		}
		out := sk.Render("v0.2.1")
		if !strings.Contains(string(out), "\n  version: \"0.2.1\"\n") || !strings.Contains(string(out), "\n---\n"+Marker("0.2.1")+"\n") {
			t.Errorf("%s: version or marker missing", sk.Name)
		}
		if !BodyEqual(out, sk.Raw()) || !BodyEqual(out, sk.Render("9.9.9")) {
			t.Errorf("%s: body must equal the committed file apart from version", sk.Name)
		}
	}
	if _, ok := ByName("nope"); ok {
		t.Error("ByName should miss an unknown skill")
	}
}

func TestFrontmatter(t *testing.T) {
	for _, sk := range Set() {
		fm := string(sk.Frontmatter("v1.2.3"))
		if !strings.HasPrefix(fm, "---\nname: "+sk.Name+"\n") || !strings.HasSuffix(fm, "\n---\n") || !strings.Contains(fm, "\n  version: \"1.2.3\"\n") || strings.Contains(fm, "installed by particulars") {
			t.Errorf("%s frontmatter:\n%s", sk.Name, fm)
		}
		if !strings.HasPrefix(string(sk.Render("1.2.3")), fm) {
			t.Errorf("%s: Frontmatter should prefix Render", sk.Name)
		}
	}
}

func TestReconcileSplit(t *testing.T) {
	core := string(Core().Body())
	rec, ok := ByName("particulars-reconcile")
	if !ok {
		t.Fatal("reconcile skill missing")
	}
	rb := string(rec.Body())
	if strings.Contains(core, "## Rules for syntheses") || !strings.Contains(rb, "## Rules for syntheses") {
		t.Error("Rules for syntheses must live only in the reconcile skill")
	}
	for _, want := range []string{"particulars-reconcile", "Read it before you write a synthesis", "particulars conflicts", "particulars unresolved", "particulars synthesis create", "Recall and find **before** you assert"} {
		if !strings.Contains(core, want) {
			t.Errorf("core should keep %q", want)
		}
	}
	opening := strings.SplitN(strings.TrimSpace(rb), "\n\n", 2)[0]
	if !strings.Contains(opening, "extends the `particulars` skill") || !strings.Contains(opening, "read it first") {
		t.Error("reconcile should open by naming the skill it extends and saying to read it first")
	}
	for _, want := range []string{"--concludes false", "settles", "open: true"} {
		if !strings.Contains(rb, want) {
			t.Errorf("reconcile should teach %q", want)
		}
	}
}

func TestAgentsSectionCarriesTheSet(t *testing.T) {
	s := string(RenderAgentsSection("1.0.0"))
	ci := strings.Index(s, "\n## particulars — capturing knowledge\n")
	ri := strings.Index(s, "\n### particulars-reconcile — reconciling knowledge\n")
	if ci < 0 || ri < ci {
		t.Fatalf("section should hold core then reconcile:\n%s", s[:200])
	}
	if !strings.Contains(s[ri:], "\n#### Rules for syntheses\n") || strings.Contains(s, "\n### Rules for syntheses\n") {
		t.Error("reconcile headings should be demoted two levels")
	}
	if !strings.Contains(s[:ri], "\n### The loop\n") {
		t.Error("core headings should be demoted one level")
	}
}

func TestReconcileCursorRule(t *testing.T) {
	rec, _ := ByName("particulars-reconcile")
	out := string(rec.RenderCursorRule("1.0.0"))
	if !strings.HasPrefix(out, "---\ndescription: \""+rec.Description()+"\"\nalwaysApply: false\n---\n") || !strings.Contains(out, "This skill extends") {
		t.Errorf("reconcile cursor rule:\n%s", out[:300])
	}
}
