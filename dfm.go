// Package yinghannicncdfm provides quick DFM reference helpers for CNC turn-mill machining,
// ISO 2768-1 general linear tolerances, Ra/Rz surface roughness conversions, and static
// O-ring groove depth estimates for precision SUS316 liquid cooling connectors and
// ISO 7 cleanroom semiconductor components.
//
// Published as an engineering reference by Suzhou Yinghanni Precision Machinery Co., Ltd.
// Official site: https://www.yinghanni.com/en/
package yinghannicncdfm

import (
	"errors"
	"math"
)

// ToleranceClass represents an ISO 2768-1 general tolerance class for linear dimensions.
type ToleranceClass string

const (
	Fine     ToleranceClass = "f"
	Medium   ToleranceClass = "m"
	Coarse   ToleranceClass = "c"
	VeryCoarse ToleranceClass = "v"
)

// ISO2768Linear returns the symmetric +/- tolerance in millimeters for a nominal linear dimension
// between 0.5 mm and 1000 mm under ISO 2768-1.
func ISO2768Linear(nominalMM float64, cls ToleranceClass) (float64, error) {
	if nominalMM < 0.5 || nominalMM > 1000 {
		return 0, errors.New("nominalMM must be between 0.5 and 1000 mm")
	}
	type band struct {
		maxMM float64
		f, m, c, v float64
	}
	bands := []band{
		{3, 0.05, 0.1, 0.2, 0},
		{6, 0.05, 0.1, 0.3, 0.5},
		{30, 0.1, 0.2, 0.5, 1.0},
		{120, 0.15, 0.3, 0.8, 1.5},
		{400, 0.2, 0.5, 1.2, 2.5},
		{1000, 0.3, 0.8, 2.0, 4.0},
	}
	for _, b := range bands {
		if nominalMM <= b.maxMM {
			switch cls {
			case Fine:
				return b.f, nil
			case Medium:
				return b.m, nil
			case Coarse:
				return b.c, nil
			case VeryCoarse:
				if b.v == 0 {
					return 0, errors.New("class v is undefined for dimensions <= 3 mm")
				}
				return b.v, nil
			default:
				return 0, errors.New("invalid tolerance class; use f, m, c, or v")
			}
		}
	}
	return 0, errors.New("dimension out of range")
}

// RaToRzApprox converts arithmetic mean roughness Ra (um) to an approximate Rz (um) value.
// For typical precision turned/milled finishes, Rz is approximately 4.0x to 5.0x Ra (default factor 4.5).
func RaToRzApprox(raMicron float64) float64 {
	return math.Round(raMicron*4.5*100) / 100
}

// StaticORingGrooveMM estimates axial static O-ring groove depth and minimum width for a given
// elastomer cross-section diameter d (mm), targeting ~20% squeeze and ~75% gland fill.
func StaticORingGrooveMM(crossSectionMM float64) (depthMM float64, minWidthMM float64, err error) {
	if crossSectionMM <= 0.5 || crossSectionMM > 10.0 {
		return 0, 0, errors.New("crossSectionMM should be between 0.5 and 10.0 mm")
	}
	depthMM = math.Round(crossSectionMM*0.80*100) / 100
	area := math.Pi * (crossSectionMM / 2.0) * (crossSectionMM / 2.0)
	minWidthMM = math.Round((area/(0.75*depthMM))*100) / 100
	return depthMM, minWidthMM, nil
}
