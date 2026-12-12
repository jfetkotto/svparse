// lrm: 26.6
// expect: error
// kind: semantic
// error-line: 7
package p1; int a; endpackage
package p2;
  export p1::a;
endpackage
