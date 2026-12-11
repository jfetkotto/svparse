// lrm: 26.6
// expect: error
// kind: semantic
package p1; int a; endpackage
package p2;
  export p1::a;
endpackage
