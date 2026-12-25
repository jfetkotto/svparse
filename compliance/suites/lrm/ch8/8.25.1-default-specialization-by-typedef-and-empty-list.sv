// lrm: 8.25.1 8.25
// expect: pass
// Inside the class "C::t" is the class at hand, "C#()::t" and a typedef of the
// bare name the default specialization.
module m;
  class C #(int p = 1);
    typedef logic [p - 1 : 0] t;
    typedef C D;
    localparam int Own = $bits(C::t);
    localparam int Default = $bits(C#()::t);
    localparam int ByTypedef = D::p;
    typedef C#()::t default_t;
    typedef C::t own_t;
  endclass
  if (C#(7)::Own != 7) $error("C::t is that of C#(7)");
  if (C#(7)::Default != 1) $error("C#()::t is that of C#(1)");
  if (C#(7)::ByTypedef != 1) $error("D is C#(1)");
  if ($bits(C#(7)::default_t) != 1) $error("default_t has one bit");
  if ($bits(C#(7)::own_t) != 7) $error("own_t has 7 bits");
endmodule
