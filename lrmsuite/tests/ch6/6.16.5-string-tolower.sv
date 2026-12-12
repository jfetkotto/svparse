// lrm: 6.16.5 6.16
// expect: pass
// tolower returns a lower-case copy.
module m;
  localparam string S = "Hello";
  if (S.tolower() != "hello") $error("tolower");
endmodule
