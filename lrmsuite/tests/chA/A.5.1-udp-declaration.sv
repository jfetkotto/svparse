// lrm: A.5.1
// expect: pass
// A UDP has an ANSI or non-ANSI header and an optional end label.
primitive c1 (output y, input a, b);
  table 0 0 : 0; 0 1 : 1; 1 ? : x; endtable
endprimitive
primitive c2 (y, a); output y; input a; table 0 : 1; 1 : 0; endtable endprimitive : c2
extern primitive c3 (output y, input a);
