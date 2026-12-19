// lrm: 5.6.1 23.2.2.1
// expect: pass
// A non-ANSI port listed escaped is declared by its plain name in the body,
// and the reverse.
module sub(\a , b, \c );
  input a;
  output \b ;
  input logic [3:0] c;
  assign b = \a ^ c[0];
  if ($bits(\c ) != 4) $error("port c");
endmodule
module m;
  logic x, y;
  logic [3:0] z;
  sub u(.a(x), .b(y), .c(z));
endmodule
