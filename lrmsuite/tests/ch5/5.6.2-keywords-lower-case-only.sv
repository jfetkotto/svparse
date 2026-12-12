// lrm: 5.6.2 B
// expect: pass
// Keywords are lower case; "Module" and "WIRE" are ordinary identifiers.
module m;
  wire Module, WIRE, Begin;
  assign Module = 1'b0;
endmodule
