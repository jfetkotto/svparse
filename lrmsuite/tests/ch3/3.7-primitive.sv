// lrm: 3.7
// expect: pass
// A user-defined primitive is a truth table instantiated like a gate.
primitive inv (output y, input a);
  table 0 : 1; 1 : 0; endtable
endprimitive
module m (input a, output y); inv u (y, a); endmodule
