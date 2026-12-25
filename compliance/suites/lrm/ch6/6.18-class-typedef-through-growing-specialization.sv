// lrm: 6.18 8.25
// expect: error
// kind: semantic
// error-line: 9
// Each specialization needs the type of the next one, whose parameter has
// another value every time, so none is ever defined.
module m;
  class C #(int i = 0);
    typedef struct { int a; C#(i + 1)::A b; } A;
  endclass
  C#(2)::A x;
endmodule
