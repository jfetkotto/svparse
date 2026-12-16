// lrm: 26.4
// expect: error
// kind: syntax
// error-line: 9
// The same footnote covers the header of an extern declaration.
package p;
endpackage

extern interface i import p::*;
