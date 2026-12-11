// lrm: 5.6.1 5.6.2
// expect: pass
// Escaping a keyword makes it an identifier.
module m;
  wire \module ;
  wire \wire ;
  assign \module = 1'b0;
endmodule
