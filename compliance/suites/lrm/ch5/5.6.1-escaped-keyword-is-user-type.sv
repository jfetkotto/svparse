// lrm: 5.6.1
// expect: pass
// An escaped keyword is a user-defined identifier: "\int " names the typedef,
// not the built-in type int.
module m;
  typedef logic [3:0] \int ;
  \int x;
  int y;
  if ($bits(x) != 4) $error("escaped int is the typedef");
  if ($bits(y) != 32) $error("int is the keyword");
endmodule
