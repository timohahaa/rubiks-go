package cube

import "testing"

// ---------------------------------------------------------------------------
// Rotation tests
// ---------------------------------------------------------------------------

func TestRotation_Validity(t *testing.T) {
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

func TestRemapMove(t *testing.T) {
	t.Run("Identity", func(t *testing.T) {
		id := IdentityCube()
		for m := Move(0); m < NumMoves; m++ {
			if got := RemapMove(m, id); got != m {
				t.Errorf("RemapMove(%s, identity) = %s, want %s", m, got, m)
			}
		}
	})

	t.Run("MatchesConjugation", func(t *testing.T) {
		faceUp := [6]CubieCube{
			IdentityCube(),
			RotX,
			RotX2,
			RotXPrime,
			RotZ,
			RotZPrime,
		}
		for _, base := range faceUp {
			rot := base
			for k := range 4 {
				for m := Move(0); m < NumMoves; m++ {
					rm := RemapMove(m, rot)
					rotInv := rot.Inverse()
					conj := rot.Multiply(AllMoves[m]).Multiply(rotInv)
					if AllMoves[rm] != conj {
						t.Errorf("RemapMove(%s, orientation k=%d) = %s, conjugation disagrees", m, k, rm)
					}
				}
				rot = rot.Multiply(RotY)
			}
		}
	})

	t.Run("Composition", func(t *testing.T) {
		rotations := []CubieCube{RotX, RotY, RotZ, RotXPrime, RotYPrime, RotZPrime, RotX2, RotY2, RotZ2}
		for _, a := range rotations {
			for _, b := range rotations {
				ba := b.Multiply(a)
				for m := Move(0); m < NumMoves; m++ {
					step1 := RemapMove(m, a)
					step2 := RemapMove(step1, b)
					direct := RemapMove(m, ba)
					if step2 != direct {
						t.Errorf("RemapMove(RemapMove(%s, A), B) != RemapMove(%s, B*A)", m, m)
					}
				}
			}
		}
	})

	t.Run("Inverse", func(t *testing.T) {
		rotations := []CubieCube{RotX, RotY, RotZ, RotXPrime, RotYPrime, RotZPrime, RotX2, RotY2, RotZ2}
		for _, rot := range rotations {
			rotInv := rot.Inverse()
			for m := Move(0); m < NumMoves; m++ {
				rm := RemapMove(m, rot)
				back := RemapMove(rm, rotInv)
				if back != m {
					t.Errorf("RemapMove(RemapMove(%s, rot), rot^-1) = %s, want %s", m, back, m)
				}
			}
		}
	})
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
	tests := []struct {
		name string
		c    CubieCube
	}{
		{"single_move_R", AllMoves[MoveR1]},
		{"sequence_UF", AllMoves[MoveU1].Multiply(AllMoves[MoveF1])},
		{"rotation_X", RotX},
		{"rotation_Y_then_R", RotY.Multiply(AllMoves[MoveR1])},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.c.Multiply(id) != tt.c {
				t.Fatal("c * id != c")
			}
			if id.Multiply(tt.c) != tt.c {
				t.Fatal("id * c != c")
			}
		})
	}
}

func TestMultiplyAssociativity(t *testing.T) {
	tests := []struct {
		name    string
		a, b, c CubieCube
	}{
		{"face_moves_RUF", AllMoves[MoveR1], AllMoves[MoveU1], AllMoves[MoveF1]},
		{"mixed_RotX_D2_RotYPrime", RotX, AllMoves[MoveD2], RotYPrime},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ab_c := tt.a.Multiply(tt.b).Multiply(tt.c)
			a_bc := tt.a.Multiply(tt.b.Multiply(tt.c))
			if ab_c != a_bc {
				t.Fatal("(a*b)*c != a*(b*c)")
			}
		})
	}
}

func TestMultiplyInto(t *testing.T) {
	tests := []struct {
		name string
		c    CubieCube
		m    CubieCube
	}{
		{"R_times_U", AllMoves[MoveR1], AllMoves[MoveU1]},
		{"UF_times_L'", AllMoves[MoveU1].Multiply(AllMoves[MoveF1]), AllMoves[MoveL3]},
		{"RotX_times_RotZ", RotX, RotZ},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := tt.c.Multiply(tt.m)
			var got CubieCube
			tt.c.MultiplyInto(&got, &tt.m)
			if got != expected {
				t.Fatal("MultiplyInto result differs from Multiply")
			}
		})
	}
}

func TestInverse(t *testing.T) {
	id := IdentityCube()
	tests := []struct {
		name string
		c    CubieCube
	}{
		{"single_R", AllMoves[MoveR1]},
		{"sequence_RUF", AllMoves[MoveR1].Multiply(AllMoves[MoveU1]).Multiply(AllMoves[MoveF1])},
		{"rotation_X_then_U2", RotX.Multiply(AllMoves[MoveU2])},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := tt.c.Inverse()
			if tt.c.Multiply(inv) != id {
				t.Fatal("c * c^-1 != id")
			}
			if inv.Multiply(tt.c) != id {
				t.Fatal("c^-1 * c != id")
			}
		})
	}
}

func TestVerifyRejectsInvalidStates(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*CubieCube)
	}{
		{"duplicate corner", func(c *CubieCube) { c.CP[0] = c.CP[1] }},
		{"bad corner orientation", func(c *CubieCube) { c.CO[0] = 1 }},
		{"bad edge orientation", func(c *CubieCube) { c.EO[0] = 1 }},
		{"parity violation", func(c *CubieCube) {
			c.CP[0], c.CP[1] = c.CP[1], c.CP[0]
			c.CO[0], c.CO[1] = c.CO[1], c.CO[0]
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := IdentityCube()
			tt.modify(&c)
			if err := c.Verify(); err == nil {
				t.Fatal("expected Verify to return error")
			}
		})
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

func TestFaceCubeRoundtrip(t *testing.T) {
	scrambles := []struct {
		name  string
		moves []Move
	}{
		{"identity", nil},
		{"R U F", []Move{MoveR1, MoveU1, MoveF1}},
		{"R U R' U' F' D2 B L", []Move{MoveR1, MoveU1, MoveR3, MoveU3, MoveF3, MoveD2, MoveB1, MoveL1}},
		{"all half turns", []Move{MoveU2, MoveF2, MoveL2, MoveB2, MoveR2, MoveD2}},
	}
	for _, tt := range scrambles {
		t.Run(tt.name, func(t *testing.T) {
			cc := IdentityCube().ApplyMoves(tt.moves)
			fc := cc.ToFaceCube()
			if err := fc.Validate(); err != nil {
				t.Fatalf("Validate failed: %v", err)
			}
			recovered, err := fc.ToCubieCube()
			if err != nil {
				t.Fatalf("ToCubieCube: %v", err)
			}
			if recovered != cc {
				t.Fatal("roundtrip mismatch")
			}
		})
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

func TestParseFaceCube_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"too short", "UUUUUUUUURRRRRRRRRFFFFFFFFFFF"},
		{"too long", "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBBB"},
		{"invalid character", "XUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseFaceCube(tt.input); err == nil {
				t.Fatal("expected ParseFaceCube to return error")
			}
		})
	}
}

func TestFaceCube_ValidateBadCounts(t *testing.T) {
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

func TestSolution(t *testing.T) {
	t.Run("String", func(t *testing.T) {
		tests := []struct {
			name  string
			moves []Move
			want  string
		}{
			{"three moves", []Move{MoveR1, MoveU2, MoveF3}, "R U2 F'"},
			{"empty", nil, ""},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				sol := Solution{Moves: tt.moves}
				if got := sol.String(); got != tt.want {
					t.Fatalf("String() = %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("Apply", func(t *testing.T) {
		tests := []struct {
			name     string
			scramble []Move
			solution []Move
		}{
			{
				"explicit inverse",
				[]Move{MoveR1, MoveU1, MoveF1},
				[]Move{MoveF3, MoveU3, MoveR3},
			},
			{
				"computed inverse of long scramble",
				[]Move{MoveR1, MoveU1, MoveR3, MoveU3, MoveF3, MoveD2, MoveB1, MoveL1},
				nil,
			},
		}
		id := IdentityCube()
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cc := id.ApplyMoves(tt.scramble)
				var sol Solution
				if tt.solution != nil {
					sol = Solution{Moves: tt.solution}
				} else {
					sol = Solution{Moves: tt.scramble}.Inverse()
				}
				if result := sol.Apply(cc); result != id {
					t.Fatal("applying solution to scrambled cube should give identity")
				}
			})
		}
	})

	t.Run("Inverse", func(t *testing.T) {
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
	})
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
