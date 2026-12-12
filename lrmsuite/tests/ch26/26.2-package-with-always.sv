// lrm: 26.2
// expect: error
// kind: syntax
// error-line: 7
package p;
  logic a;
  always @(a) ;
endpackage
