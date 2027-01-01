// lrm: 6.20.2 6.20.4
// expect: pass
typedef enum bit [3:0] {A = 10, B = 9} E;

class C #(parameter P = A);
  localparam Q = P;
endclass

module child #(parameter P = A, parameter logic [3:0] expected = A);
  if (type(P) != type(logic [3:0]) || P !== expected) $error("module parameter");
endmodule

module top;
  child plain();
  child #(1'bx ? A : B, 4'b10xx) overridden();
  localparam M = 1'bx ? A : B;
  localparam L = ~((1'bx ? A : B) | bit'(1));
  localparam bit [3:0] V = L;
  if (type(M) != type(logic [3:0]) || M !== 4'b10xx) $error("enum conditional");
  if (type(L) != type(logic [3:0]) || L !== 4'b01x0) $error("operator result");
  if (V !== 4'b0100) $error("explicit two-state conversion");
  if (type(C#()::P) != type(logic [3:0])) $error("class default");
  if (type(C#(1'bx ? A : B)::P) != type(logic [3:0])) $error("class override");
  if (C#(1'bx ? A : B)::Q !== 4'b10xx) $error("class localparam");
endmodule
