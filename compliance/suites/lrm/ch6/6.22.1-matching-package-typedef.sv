// lrm: 6.22.1 6.22.2
// expect: pass
// A package's typedef matches itself wherever it is imported (rule h), so
// objects declared with it in different scopes are assignable.
package p;
  typedef struct { int A; } t_1;
endpackage
module sub;
  import p::t_1;
  t_1 v;
endmodule
module top;
  import p::t_1;
  t_1 w;
  sub s ();
  initial begin
    w = s.v;
    s.v = w;
  end
endmodule
