// lrm: 9.2.1
// expect: error
// kind: syntax
// error-line: 8
// A procedure belongs to a module, interface, program or checker.
package p;
  int x;
  initial x = 1;
endpackage
