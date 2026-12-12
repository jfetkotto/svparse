// lrm: 26.2
// expect: error
// kind: semantic
// error-line: 8
// A package has no processes, so a net declaration with an implicit continuous
// assignment is not allowed in it.
package p;
  wire w = 1'b0;
endpackage
