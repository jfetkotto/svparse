// lrm: 6.22.2
// expect: error
// kind: semantic
// error-line: 18
// A type declared inside a module is a different type in each instance of it,
// even when the instances have the same parameter values (rule 4); a type
// taken from a parameter is the same in both.
module unit #(parameter type T = int) ();
  typedef struct { int f; } own_t;
  own_t o;
  T p;
endmodule
module top;
  unit #(.T(byte)) a ();
  unit #(.T(byte)) b ();
  initial begin
    a.p = b.p;
    a.o = b.o;
  end
endmodule
