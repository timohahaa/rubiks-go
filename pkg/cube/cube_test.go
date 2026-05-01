package cube

import "testing"

// ---------------------------------------------------------------------------
// Rotation tests
// ---------------------------------------------------------------------------

func TestRotationsVerify(t *testing.T) {
	// Double rotations are in the Rubik's group and pass full Verify.
	doubles := []struct {
		name string
		c    CubieCube
	}{
		{"RotX2", RotX2},
		{"RotY2", RotY2},
		{"RotZ2", RotZ2},
	}
	for _, tt := range doubles {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.c.Verify(); err != nil {
				t.Fatalf("Verify failed: %v", err)
			}
		})
	}

	// Quarter rotations are NOT in the face-turn Rubik's group (odd edge parity,
	// even corner parity) so they fail parity check. We verify structural validity:
	// no duplicate pieces and correct orientation sums.
	quarters := []struct {
		name string
		c    CubieCube
	}{
		{"RotX", RotX},
		{"RotXPrime", RotXPrime},
		{"RotY", RotY},
		{"RotYPrime", RotYPrime},
		{"RotZ", RotZ},
		{"RotZPrime", RotZPrime},
	}
	for _, tt := range quarters {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.c.verifyCorners(); err != nil {
				t.Fatalf("corner check failed: %v", err)
			}
			if err := tt.c.verifyEdges(); err != nil {
				t.Fatalf("edge check failed: %v", err)
			}
		})
	}
}

func TestRotationsOrder4(t *testing.T) {
	id := IdentityCube()
	rots := []struct {
		name string
		c    CubieCube
	}{
		{"RotX", RotX},
		{"RotY", RotY},
		{"RotZ", RotZ},
	}
	for _, tt := range rots {
		t.Run(tt.name, func(t *testing.T) {
			r := tt.c
			r = r.Multiply(tt.c)
			r = r.Multiply(tt.c)
			r = r.Multiply(tt.c)
			if r != id {
				t.Fatalf("%s^4 != identity", tt.name)
			}
		})
	}
}

func TestRotationsInverse(t *testing.T) {
	id := IdentityCube()
	tests := []struct {
		name  string
		rot   CubieCube
		prime CubieCube
	}{
		{"X", RotX, RotXPrime},
		{"Y", RotY, RotYPrime},
		{"Z", RotZ, RotZPrime},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rot.Multiply(tt.prime); got != id {
				t.Fatalf("Rot%s * Rot%sPrime != identity", tt.name, tt.name)
			}
			if got := tt.prime.Multiply(tt.rot); got != id {
				t.Fatalf("Rot%sPrime * Rot%s != identity", tt.name, tt.name)
			}
		})
	}
}

func TestRotationsDouble(t *testing.T) {
	tests := []struct {
		name string
		rot  CubieCube
		rot2 CubieCube
	}{
		{"X", RotX, RotX2},
		{"Y", RotY, RotY2},
		{"Z", RotZ, RotZ2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			computed := tt.rot.Multiply(tt.rot)
			if computed != tt.rot2 {
				t.Fatalf("Rot%s * Rot%s != Rot%s2", tt.name, tt.name, tt.name)
			}
		})
	}
}

func TestRotationsConjugation(t *testing.T) {
	conjugate := func(s, m, sInv CubieCube) CubieCube {
		return s.Multiply(m).Multiply(sInv)
	}

	tests := []struct {
		name     string
		rot      CubieCube
		rotPrime CubieCube
		move     Move
		want     Move
	}{
		// x conjugation: U→B, F→U, D→F, B→D; R,L invariant
		{"x*U*x'=B", RotX, RotXPrime, MoveU1, MoveB1},
		{"x*F*x'=U", RotX, RotXPrime, MoveF1, MoveU1},
		{"x*D*x'=F", RotX, RotXPrime, MoveD1, MoveF1},
		{"x*B*x'=D", RotX, RotXPrime, MoveB1, MoveD1},
		{"x*R*x'=R", RotX, RotXPrime, MoveR1, MoveR1},
		{"x*L*x'=L", RotX, RotXPrime, MoveL1, MoveL1},

		// y conjugation: F→L, R→F, B→R, L→B; U,D invariant
		{"y*F*y'=L", RotY, RotYPrime, MoveF1, MoveL1},
		{"y*R*y'=F", RotY, RotYPrime, MoveR1, MoveF1},
		{"y*B*y'=R", RotY, RotYPrime, MoveB1, MoveR1},
		{"y*L*y'=B", RotY, RotYPrime, MoveL1, MoveB1},
		{"y*U*y'=U", RotY, RotYPrime, MoveU1, MoveU1},
		{"y*D*y'=D", RotY, RotYPrime, MoveD1, MoveD1},

		// z conjugation: z sends U→R→D→L→U, so z*M*z' = preimage of M's face.
		// L→U so z*U*z'=L, U→R so z*R*z'=U, R→D so z*D*z'=R, D→L so z*L*z'=D
		{"z*U*z'=L", RotZ, RotZPrime, MoveU1, MoveL1},
		{"z*R*z'=U", RotZ, RotZPrime, MoveR1, MoveU1},
		{"z*D*z'=R", RotZ, RotZPrime, MoveD1, MoveR1},
		{"z*L*z'=D", RotZ, RotZPrime, MoveL1, MoveD1},
		{"z*F*z'=F", RotZ, RotZPrime, MoveF1, MoveF1},
		{"z*B*z'=B", RotZ, RotZPrime, MoveB1, MoveB1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conjugate(tt.rot, AllMoves[tt.move], tt.rotPrime)
			want := AllMoves[tt.want]
			if got != want {
				t.Fatalf("got %+v, want %s CubieCube", got, tt.want)
			}
		})
	}
}

func TestRemapMoveByY(t *testing.T) {
	id := IdentityCube()
	yPow := [4]CubieCube{id, RotY, RotY2, RotY.Multiply(RotY).Multiply(RotY)}
	yPowInv := [4]CubieCube{id, RotYPrime, RotY2, RotYPrime.Multiply(RotYPrime).Multiply(RotYPrime)}

	for power := 0; power < 4; power++ {
		for m := Move(0); m < NumMoves; m++ {
			remapped := RemapMoveByY(m, power)
			got := AllMoves[remapped]
			want := yPow[power].Multiply(AllMoves[m]).Multiply(yPowInv[power])
			if got != want {
				t.Errorf("RemapMoveByY(%s, %d) = %s, but conjugation gives different result", m, power, remapped)
			}
		}
	}
}

func TestRemapMoveByYNegativePower(t *testing.T) {
	for m := Move(0); m < NumMoves; m++ {
		if RemapMoveByY(m, -1) != RemapMoveByY(m, 3) {
			t.Errorf("RemapMoveByY(%s, -1) != RemapMoveByY(%s, 3)", m, m)
		}
		if RemapMoveByY(m, -3) != RemapMoveByY(m, 1) {
			t.Errorf("RemapMoveByY(%s, -3) != RemapMoveByY(%s, 1)", m, m)
		}
	}
}

func TestYFaceRemapIdentity(t *testing.T) {
	for i := range 6 {
		if yFaceRemap[0][i] != i {
			t.Fatalf("yFaceRemap[0][%d] = %d, want %d", i, yFaceRemap[0][i], i)
		}
	}
}

func TestYFaceRemapCycles(t *testing.T) {
	for face := range 6 {
		f := face
		for range 4 {
			f = yFaceRemap[1][f]
		}
		if f != face {
			t.Fatalf("yFaceRemap[1] applied 4 times to face %d gives %d", face, f)
		}
	}
}

func TestRemapMoveConsistency(t *testing.T) {
	yPowers := [4]CubieCube{
		IdentityCube(),
		RotY,
		RotY.Multiply(RotY),
		RotY.Multiply(RotY).Multiply(RotY),
	}
	for power := range 4 {
		for m := Move(0); m < NumMoves; m++ {
			got := RemapMove(m, yPowers[power])
			want := RemapMoveByY(m, power)
			if got != want {
				t.Errorf("RemapMove(%s, y^%d) = %s, RemapMoveByY = %s", m, power, got, want)
			}
		}
	}
}

func TestRemapMoveAllRotations(t *testing.T) {
	rotations := []struct {
		name string
		rot  CubieCube
	}{
		{"x", RotX},
		{"x'", RotXPrime},
		{"x2", RotX2},
		{"y", RotY},
		{"y'", RotYPrime},
		{"y2", RotY2},
		{"z", RotZ},
		{"z'", RotZPrime},
		{"z2", RotZ2},
	}
	for _, tc := range rotations {
		t.Run(tc.name, func(t *testing.T) {
			for m := Move(0); m < NumMoves; m++ {
				rm := RemapMove(m, tc.rot)
				// Verify: rot * M * rot^{-1} = M_remapped
				rotInv := tc.rot.Inverse()
				conj := tc.rot.Multiply(AllMoves[m]).Multiply(rotInv)
				direct := AllMoves[rm]
				if conj != direct {
					t.Errorf("RemapMove(%s, %s) = %s, but conjugation disagrees", m, tc.name, rm)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// CubieCube algebra tests
// ---------------------------------------------------------------------------

func TestIdentityCube(t *testing.T) {
	id := IdentityCube()
	if err := id.Verify(); err != nil {
		t.Fatalf("identity should be valid: %v", err)
	}
	for i := range NumCorners {
		if id.CP[i] != Corner(i) {
			t.Fatalf("CP[%d] = %d, want %d", i, id.CP[i], i)
		}
		if id.CO[i] != 0 {
			t.Fatalf("CO[%d] = %d, want 0", i, id.CO[i])
		}
	}
	for i := range NumEdges {
		if id.EP[i] != Edge(i) {
			t.Fatalf("EP[%d] = %d, want %d", i, id.EP[i], i)
		}
		if id.EO[i] != 0 {
			t.Fatalf("EO[%d] = %d, want 0", i, id.EO[i])
		}
	}
}

func TestMultiplyIdentity(t *testing.T) {
	id := IdentityCube()
	cubes := []CubieCube{
		AllMoves[MoveR1],
		AllMoves[MoveU1].Multiply(AllMoves[MoveF1]),
		RotX,
		RotY.Multiply(AllMoves[MoveR1]),
	}
	for i, c := range cubes {
		if c.Multiply(id) != c {
			t.Fatalf("case %d: c * id != c", i)
		}
		if id.Multiply(c) != c {
			t.Fatalf("case %d: id * c != c", i)
		}
	}
}

func TestMultiplyAssociativity(t *testing.T) {
	a := AllMoves[MoveR1]
	b := AllMoves[MoveU1]
	c := AllMoves[MoveF1]

	ab_c := a.Multiply(b).Multiply(c)
	a_bc := a.Multiply(b.Multiply(c))
	if ab_c != a_bc {
		t.Fatal("(R*U)*F != R*(U*F)")
	}

	a = RotX
	b = AllMoves[MoveD2]
	c = RotYPrime
	ab_c = a.Multiply(b).Multiply(c)
	a_bc = a.Multiply(b.Multiply(c))
	if ab_c != a_bc {
		t.Fatal("(RotX*D2)*RotY' != RotX*(D2*RotY')")
	}
}

func TestMultiplyIntoConsistency(t *testing.T) {
	cubes := []CubieCube{
		AllMoves[MoveR1],
		AllMoves[MoveU1].Multiply(AllMoves[MoveF1]),
		RotX,
	}
	moves := []CubieCube{
		AllMoves[MoveU1],
		AllMoves[MoveL3],
		RotZ,
	}
	for i := range cubes {
		expected := cubes[i].Multiply(moves[i])
		var got CubieCube
		cubes[i].MultiplyInto(&got, &moves[i])
		if got != expected {
			t.Fatalf("case %d: MultiplyInto result differs from Multiply", i)
		}
	}
}

func TestInverse(t *testing.T) {
	id := IdentityCube()
	cubes := []CubieCube{
		AllMoves[MoveR1],
		AllMoves[MoveR1].Multiply(AllMoves[MoveU1]).Multiply(AllMoves[MoveF1]),
		RotX.Multiply(AllMoves[MoveU2]),
	}
	for i, c := range cubes {
		inv := c.Inverse()
		if c.Multiply(inv) != id {
			t.Fatalf("case %d: c * c^-1 != id", i)
		}
		if inv.Multiply(c) != id {
			t.Fatalf("case %d: c^-1 * c != id", i)
		}
	}
}

func TestVerifyRejectsDuplicateCorner(t *testing.T) {
	c := IdentityCube()
	c.CP[0] = c.CP[1]
	if err := c.Verify(); err == nil {
		t.Fatal("expected error for duplicate corner")
	}
}

func TestVerifyRejectsBadCornerOrientation(t *testing.T) {
	c := IdentityCube()
	c.CO[0] = 1 // sum not divisible by 3
	if err := c.Verify(); err == nil {
		t.Fatal("expected error for bad corner orientation sum")
	}
}

func TestVerifyRejectsBadEdgeOrientation(t *testing.T) {
	c := IdentityCube()
	c.EO[0] = 1 // sum not divisible by 2
	if err := c.Verify(); err == nil {
		t.Fatal("expected error for bad edge orientation sum")
	}
}

func TestVerifyRejectsParityViolation(t *testing.T) {
	c := IdentityCube()
	c.CP[0], c.CP[1] = c.CP[1], c.CP[0] // single corner swap → parity mismatch
	c.CO[0], c.CO[1] = c.CO[1], c.CO[0]
	if err := c.Verify(); err == nil {
		t.Fatal("expected error for parity violation")
	}
}

// ---------------------------------------------------------------------------
// Move tests
// ---------------------------------------------------------------------------

func TestAllMovesVerify(t *testing.T) {
	for m := Move(0); m < NumMoves; m++ {
		t.Run(m.String(), func(t *testing.T) {
			if err := AllMoves[m].Verify(); err != nil {
				t.Fatalf("AllMoves[%s] invalid: %v", m, err)
			}
		})
	}
}

func TestMoveOrder(t *testing.T) {
	id := IdentityCube()
	for m := Move(0); m < NumMoves; m++ {
		t.Run(m.String(), func(t *testing.T) {
			c := AllMoves[m]
			order := 4
			if m%3 == 1 { // half turn
				order = 2
			}
			result := id
			for range order {
				result = result.Multiply(c)
			}
			if result != id {
				t.Fatalf("%s^%d != identity", m, order)
			}
		})
	}
}

func TestMoveInverseProperty(t *testing.T) {
	id := IdentityCube()
	for m := Move(0); m < NumMoves; m++ {
		inv := m.Inverse()
		result := AllMoves[m].Multiply(AllMoves[inv])
		if result != id {
			t.Fatalf("%s * %s != identity", m, inv)
		}
	}
}

func TestMoveString(t *testing.T) {
	tests := []struct {
		m    Move
		want string
	}{
		{MoveU1, "U"}, {MoveU2, "U2"}, {MoveU3, "U'"},
		{MoveR1, "R"}, {MoveR2, "R2"}, {MoveR3, "R'"},
		{MoveF1, "F"}, {MoveF2, "F2"}, {MoveF3, "F'"},
		{MoveD1, "D"}, {MoveD2, "D2"}, {MoveD3, "D'"},
		{MoveL1, "L"}, {MoveL2, "L2"}, {MoveL3, "L'"},
		{MoveB1, "B"}, {MoveB2, "B2"}, {MoveB3, "B'"},
	}
	for _, tt := range tests {
		if got := tt.m.String(); got != tt.want {
			t.Errorf("%d.String() = %q, want %q", tt.m, got, tt.want)
		}
	}
}

func TestMoveFaceAndPower(t *testing.T) {
	for m := Move(0); m < NumMoves; m++ {
		face := m.Face()
		power := m.Power()
		if face < 0 || face > 5 {
			t.Errorf("%s.Face() = %d, out of range", m, face)
		}
		if power < 1 || power > 3 {
			t.Errorf("%s.Power() = %d, out of range", m, power)
		}
		if int(m) != face*3+(power-1) {
			t.Errorf("%s: face=%d power=%d don't reconstruct move index %d", m, face, power, m)
		}
	}
}

func TestMoveIsPhase2(t *testing.T) {
	phase2Set := map[Move]bool{
		MoveU1: true, MoveU2: true, MoveU3: true,
		MoveD1: true, MoveD2: true, MoveD3: true,
		MoveR2: true, MoveF2: true, MoveL2: true, MoveB2: true,
	}
	for m := Move(0); m < NumMoves; m++ {
		want := phase2Set[m]
		if m.IsPhase2() != want {
			t.Errorf("%s.IsPhase2() = %v, want %v", m, m.IsPhase2(), want)
		}
	}
}

// ---------------------------------------------------------------------------
// FaceCube tests
// ---------------------------------------------------------------------------

func TestFaceCubeRoundtripIdentity(t *testing.T) {
	id := IdentityCube()
	fc := id.ToFaceCube()
	cc, err := fc.ToCubieCube()
	if err != nil {
		t.Fatalf("ToCubieCube: %v", err)
	}
	if cc != id {
		t.Fatal("identity roundtrip failed")
	}
}

func TestFaceCubeRoundtripScrambles(t *testing.T) {
	scrambles := [][]Move{
		{MoveR1, MoveU1, MoveF1},
		{MoveR1, MoveU1, MoveR3, MoveU3, MoveF3, MoveD2, MoveB1, MoveL1},
		{MoveU2, MoveF2, MoveL2, MoveB2, MoveR2, MoveD2},
	}
	for i, moves := range scrambles {
		cc := IdentityCube()
		for _, m := range moves {
			cc = cc.Multiply(AllMoves[m])
		}
		fc := cc.ToFaceCube()
		if err := fc.Validate(); err != nil {
			t.Fatalf("scramble %d: Validate failed: %v", i, err)
		}
		recovered, err := fc.ToCubieCube()
		if err != nil {
			t.Fatalf("scramble %d: ToCubieCube: %v", i, err)
		}
		if recovered != cc {
			t.Fatalf("scramble %d: roundtrip mismatch", i)
		}
	}
}

func TestFaceCubeSolvedString(t *testing.T) {
	id := IdentityCube()
	fc := id.ToFaceCube()
	want := "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"
	if got := fc.String(); got != want {
		t.Fatalf("solved FaceCube = %q, want %q", got, want)
	}
}

func TestFaceCubeValidateRejectsWrongLength(t *testing.T) {
	short := "UUUUUUUUURRRRRRRRRFFFFFFFFFFF"
	if _, err := ParseFaceCube(short); err == nil {
		t.Fatal("expected error for short string")
	}
	long := "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBBB" // 55 chars
	if _, err := ParseFaceCube(long); err == nil {
		t.Fatal("expected error for long string")
	}
}

func TestFaceCubeValidateRejectsInvalidChar(t *testing.T) {
	s := "XUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"
	_, err := ParseFaceCube(s)
	if err == nil {
		t.Fatal("expected error for invalid character")
	}
}

func TestFaceCubeValidateBadCounts(t *testing.T) {
	// 54 chars, valid chars, but wrong distribution (10 U, 8 R)
	s := "UUUUUUUUUURRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBBB"
	if len(s) != 54 {
		t.Skip("test string has wrong length, skipping")
	}
	fc, err := ParseFaceCube(s)
	if err != nil {
		t.Skipf("parse error (length issue): %v", err)
	}
	if err := fc.Validate(); err == nil {
		t.Fatal("expected Validate error for wrong face counts")
	}
}

// ---------------------------------------------------------------------------
// Solution tests
// ---------------------------------------------------------------------------

func TestSolutionString(t *testing.T) {
	sol := Solution{Moves: []Move{MoveR1, MoveU2, MoveF3}}
	want := "R U2 F'"
	if got := sol.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestSolutionStringEmpty(t *testing.T) {
	sol := Solution{}
	if got := sol.String(); got != "" {
		t.Fatalf("empty solution String() = %q, want empty", got)
	}
}

func TestSolutionLen(t *testing.T) {
	sol := Solution{Moves: []Move{MoveR1, MoveU2, MoveF3}}
	if sol.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", sol.Len())
	}
}

func TestSolutionApply(t *testing.T) {
	scramble := []Move{MoveR1, MoveU1, MoveF1}
	cc := IdentityCube()
	for _, m := range scramble {
		cc = cc.Multiply(AllMoves[m])
	}
	inverse := []Move{MoveF3, MoveU3, MoveR3}
	sol := Solution{Moves: inverse}
	result := sol.Apply(cc)
	if result != IdentityCube() {
		t.Fatal("applying inverse scramble should solve the cube")
	}
}

func TestSolutionInverse(t *testing.T) {
	sol := Solution{Moves: []Move{MoveR1, MoveU2, MoveF3}}
	inv := sol.Inverse()
	wantMoves := []Move{MoveF1, MoveU2, MoveR3}
	if inv.Len() != len(wantMoves) {
		t.Fatalf("inverse len = %d, want %d", inv.Len(), len(wantMoves))
	}
	for i := range inv.Moves {
		if inv.Moves[i] != wantMoves[i] {
			t.Errorf("inverse[%d] = %s, want %s", i, inv.Moves[i], wantMoves[i])
		}
	}
}

func TestSolutionApplyAndInverse(t *testing.T) {
	id := IdentityCube()
	scramble := []Move{MoveR1, MoveU1, MoveR3, MoveU3, MoveF3, MoveD2, MoveB1, MoveL1}
	cc := id
	for _, m := range scramble {
		cc = cc.Multiply(AllMoves[m])
	}
	sol := Solution{Moves: scramble}
	inv := sol.Inverse()
	result := inv.Apply(cc)
	if result != id {
		t.Fatal("sol.Inverse().Apply(scrambled) should give identity")
	}
}

func FuzzParseFaceCube(f *testing.F) {
	f.Add("UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB")
	f.Add("")
	f.Add("XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX")
	f.Add("UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBA")
	f.Add("short")

	f.Fuzz(func(t *testing.T, s string) {
		fc, err := ParseFaceCube(s)
		if err != nil {
			return
		}
		_ = fc.Validate()
	})
}
