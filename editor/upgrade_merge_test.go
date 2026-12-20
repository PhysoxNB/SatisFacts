package editor

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"satisfacts/parser"
)

type testObject struct {
	class, path string
	data        []byte // without the actor part
}

// buildTestSave makes a tiny save in the 1.0 format with one level.
func buildTestSave(objects ...testObject) *SaveData {
	put := func(buf *bytes.Buffer, values ...int32) {
		for _, v := range values {
			binary.Write(buf, binary.LittleEndian, v)
		}
	}
	var toc, blob, body bytes.Buffer
	put(&toc, int32(len(objects)))
	put(&blob, int32(len(objects)))
	for _, o := range objects {
		put(&toc, 1) // actor
		writeFStringBytes(&toc, o.class)
		writeFStringBytes(&toc, "Persistent_Level")
		writeFStringBytes(&toc, o.path)
		put(&toc, 0)
		toc.Write(make([]byte, 40)) // transform
		put(&toc, 0)

		data := append(buildActorPreamble(), o.data...)
		put(&blob, 46, 0, int32(len(data)))
		blob.Write(data)
	}
	put(&body, 0, 0, 0, 0) // size, UE5 zero, validation, sublevels
	binary.Write(&body, binary.LittleEndian, int64(toc.Len()))
	body.Write(toc.Bytes())
	binary.Write(&body, binary.LittleEndian, int64(blob.Len()))
	body.Write(blob.Bytes())
	put(&body, 0) // destroyed actors

	sd := &SaveData{Decompressed: body.Bytes(), VersionCtx: &parser.VersionContext{SaveVersion: 46, LevelVersion: 46}}
	WriteTotalBodyRestSize(sd.Decompressed, sd.VersionCtx)
	return sd
}

func objectProp(name, path string, completeTag bool) []byte {
	var value, buf bytes.Buffer
	writeFStringBytes(&value, "")
	writeFStringBytes(&value, path)
	writeFStringBytes(&buf, name)
	writeFStringBytes(&buf, "ObjectProperty")
	if completeTag {
		binary.Write(&buf, binary.LittleEndian, int32(0)) // child count
	}
	binary.Write(&buf, binary.LittleEndian, int32(value.Len()))
	if !completeTag {
		binary.Write(&buf, binary.LittleEndian, int32(0)) // index
	}
	buf.WriteByte(0)
	buf.Write(value.Bytes())
	return buf.Bytes()
}

// props returns the object properties of the object with the given path name.
func props(t *testing.T, sd *SaveData, path string) (class string, values map[string]string) {
	t.Helper()
	_, levels, _, _, err := ParseBodyLevels(sd.Decompressed, sd.VersionCtx)
	if err != nil {
		t.Fatal(err)
	}
	l := levels[0]
	headers, err := parser.ParseObjectHeaders(parser.NewBinaryReader(sd.Decompressed[l.TocDataStart+4:l.TocDataEnd]), sd.VersionCtx, int(l.ObjectCount))
	if err != nil {
		t.Fatal(err)
	}
	for i, h := range headers {
		if h.Reference.PathName != path {
			continue
		}
		start := l.DataBlobStart + l.DataObjOffsets[i] + 12
		data := sd.Decompressed[start : start+l.DataObjSizes[i]-12]
		values = map[string]string{}
		WalkObjectProperties(data, true, false, func(it PropIteration) bool {
			r := parser.NewBinaryReader(data[it.ValuePos:])
			r.ReadString()
			values[it.Name] = r.ReadString()
			return true
		})
		return h.ClassName, values
	}
	t.Fatalf("no object called %s", path)
	return "", nil
}

func beltRecipe(name string) string {
	return "/Game/FactoryGame/Recipes/Buildings/Recipe_" + name + ".Recipe_" + name + "_C"
}

func upgradeTestSave() *SaveData {
	belt := func(mk string) string {
		return "/Game/FactoryGame/Buildable/Factory/ConveyorBeltMk" + mk + "/Build_ConveyorBeltMk" + mk + ".Build_ConveyorBeltMk" + mk + "_C"
	}
	return buildTestSave(
		testObject{belt("1"), "L.Build_ConveyorBeltMk1_C_111", buildLegacyPropList(
			objectProp("mBuiltWithRecipe", beltRecipe("ConveyorBeltMk1"), false))},
		testObject{"/Game/X/Build_Smelter.Build_Smelter_C", "L.Smelter", buildLegacyPropList(
			objectProp("mBelt", "L.Build_ConveyorBeltMk1_C_111.ConveyorAny0", false))},
		testObject{"/Script/FactoryGame.FGRecipeManager", "L.RecipeManager", buildLegacyPropList(
			objectProp("r1", beltRecipe("ConveyorBeltMk1"), false),
			objectProp("r2", beltRecipe("ConveyorBeltMk3"), false),
			objectProp("r3", beltRecipe("ConveyorLiftMk2"), false),
			objectProp("r4", beltRecipe("Pipeline"), false))},
		testObject{"/Game/FactoryGame/Buildable/Factory/Pipeline/Build_Pipeline.Build_Pipeline_C", "L.Build_Pipeline_C_5", buildLegacyPropList(
			objectProp("mBuiltWithRecipe", beltRecipe("Pipeline"), false),
			objectProp("mAfter", "still here", false))},
	)
}

func TestUpgradeOnlyChangesBeltsAndPipes(t *testing.T) {
	sd := upgradeTestSave()
	_, unlocked := props(t, sd, "L.RecipeManager")

	res, err := UpgradeBelts(sd, UpgradeBeltsOptions{UpgradeBelts: true, UpgradeLifts: true, UpgradePipes: true, TargetMk: 6})
	if err != nil {
		t.Fatal(err)
	}
	assertBodyIntact(t, sd, "after upgrade")
	if res.Upgraded != 2 {
		t.Errorf("upgraded %d, want the belt and the pipe", res.Upgraded)
	}

	class, belt := props(t, sd, "L.Build_ConveyorBeltMk6_C_111")
	if !strings.HasSuffix(class, "ConveyorBeltMk6/Build_ConveyorBeltMk6.Build_ConveyorBeltMk6_C") || belt["mBuiltWithRecipe"] != beltRecipe("ConveyorBeltMk6") {
		t.Errorf("belt not fully upgraded: %s %v", class, belt)
	}
	if _, smelter := props(t, sd, "L.Smelter"); smelter["mBelt"] != "L.Build_ConveyorBeltMk6_C_111.ConveyorAny0" {
		t.Errorf("smelter lost its belt: %v", smelter)
	}
	_, after := props(t, sd, "L.RecipeManager")
	for name, recipe := range unlocked {
		if after[name] != recipe {
			t.Errorf("unlocked recipe changed: %s -> %s", recipe, after[name])
		}
	}
	class, pipe := props(t, sd, "L.Build_Pipeline_C_5")
	if !strings.HasSuffix(class, ".Build_PipelineMK2_C") || pipe["mBuiltWithRecipe"] != beltRecipe("PipelineMK2") || pipe["mAfter"] != "still here" {
		t.Errorf("pipe not fully upgraded: %s %v", class, pipe)
	}
}

func TestUnlockedMk(t *testing.T) {
	sd := upgradeTestSave()
	if belt, lift, pipe, ok := UnlockedMk(sd.Decompressed, sd.VersionCtx); belt != 3 || lift != 2 || pipe != 1 || !ok {
		t.Errorf("got %d/%d/%d (%v), want 3/2/1", belt, lift, pipe, ok)
	}
	empty := buildTestSave(testObject{"/Script/FactoryGame.FGRecipeManager", "L.RecipeManager", buildLegacyPropList()})
	if _, _, _, ok := UnlockedMk(empty.Decompressed, empty.VersionCtx); ok {
		t.Error("a save without recipes should fall back to the HUB tier")
	}
}

func TestUpgradePipeRecipeCompleteTag(t *testing.T) {
	build := func(recipe string) []byte {
		data := buildCompleteTagPropList(objectProp("mBuiltWithRecipe", recipe, true), buildCompleteTagIntProp("mAfter", 7))
		obj := binary.LittleEndian.AppendUint32(nil, uint32(len(data)))
		return append(append(obj, data...), "tail"...)
	}
	got := upgradePipeRecipe(build(beltRecipe("Pipeline_NoIndicator")), 0, false, true)
	if !bytes.Equal(got, build(beltRecipe("PipelineMK2_NoIndicator"))) {
		t.Errorf("wrong result: %q", got)
	}
	other := build("/Game/Mod/Recipe_Other.Recipe_Other_C")
	if !bytes.Equal(upgradePipeRecipe(other, 0, false, true), other) {
		t.Error("an unknown recipe must stay as it is")
	}
}

func TestMergeCategories(t *testing.T) {
	category := func(name string) BlueprintCategoryRecord {
		return BlueprintCategoryRecord{CategoryName: name, SubCategories: []BlueprintSubCategory{
			{SubCategoryName: "Sub", BlueprintNames: []string{name + " blueprint"}}}}
	}
	for _, completeTag := range []bool{false, true} {
		load := func(cats ...BlueprintCategoryRecord) (*BlueprintSubsystemInfo, *SaveData) {
			value := SerializeCategoryRecords(cats, completeTag)
			w := &bpWriter{}
			if completeTag {
				w.writeU8(0)
			}
			sizePos := w.writePropHeaderArray("mBlueprintCategoryRecords", "StructProperty", "BlueprintCategoryRecord", completeTag, 0)
			w.patchI32(sizePos, int32(len(value)))
			w.buf = append(w.buf, value...)
			w.writeFName("None")

			sd := &SaveData{Decompressed: w.bytes()}
			info := &BlueprintSubsystemInfo{UseCompleteTag: completeTag, BinaryDataSize: len(sd.Decompressed)}
			if err := LocateCategoryRecordsProperty(info, sd); err != nil {
				t.Fatal(err)
			}
			return info, sd
		}
		srcCats := []BlueprintCategoryRecord{category("power"), category("Trains")}
		srcInfo, src := load(srcCats...)
		tgtInfo, tgt := load(category("Power"), category("Walls"))
		// Merging is the same as writing all of them in one go.
		want := SerializeCategoryRecords([]BlueprintCategoryRecord{category("Power"), category("Walls"), category("Trains")}, completeTag)

		merged, count, err := mergeCategoryRecordsBinary(srcInfo, tgtInfo, src, tgt)
		if err != nil || count != 3 || !bytes.Equal(merged, want) {
			t.Errorf("complete tag %v: save merge is wrong (%d categories, %v)", completeTag, count, err)
		}
		merged, count, err = mergePresetIntoTarget(SerializeCategoryRecords(srcCats, completeTag), completeTag, srcCats, tgtInfo, tgt)
		if err != nil || count != 3 || !bytes.Equal(merged, want) {
			t.Errorf("complete tag %v: preset merge is wrong (%d categories, %v)", completeTag, count, err)
		}
	}
}

// Two belts with the same ID would end up with the same name. One gets a new ID,
// and nothing else that happens to share the ID may be renamed.
func TestUpgradeResolvesSharedIDs(t *testing.T) {
	none := buildLegacyPropList()
	sd := buildTestSave(
		testObject{"/X/Build_ConveyorBeltMk1.Build_ConveyorBeltMk1_C", "L.Build_ConveyorBeltMk1_C_111", none},
		testObject{"/X/Build_ConveyorBeltMk6.Build_ConveyorBeltMk6_C", "L.Build_ConveyorBeltMk6_C_111", none},
		testObject{"/X/Build_ConveyorBeltMk1.Build_ConveyorBeltMk1_C", "L.Build_ConveyorBeltMk1_C_1112", none},
		testObject{"/X/Build_AssemblerMk1.Build_AssemblerMk1_C", "L.Build_AssemblerMk1_C_111", none},
	)
	if _, err := UpgradeBelts(sd, UpgradeBeltsOptions{UpgradeBelts: true, TargetMk: 6}); err != nil {
		t.Fatal(err)
	}
	assertBodyIntact(t, sd, "after upgrade")
	for _, path := range []string{"L.Build_ConveyorBeltMk6_C_999", "L.Build_ConveyorBeltMk6_C_111", "L.Build_ConveyorBeltMk6_C_1112", "L.Build_AssemblerMk1_C_111"} {
		props(t, sd, path)
	}
}
