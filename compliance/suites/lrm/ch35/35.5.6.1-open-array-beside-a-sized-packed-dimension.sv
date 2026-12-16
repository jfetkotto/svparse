// lrm: 35.5.6.1
// expect: error
// kind: semantic
// error-line: 6
// An unsized dimension shall be the sole packed dimension of a formal argument.
import "DPI-C" function void f1(bit [] [1:3] a);
import "DPI-C" function void f2(bit [3:0] [] a);
