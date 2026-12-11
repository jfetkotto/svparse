// lrm: A.4.1 A.4.1.1 A.4.1.2 A.4.1.3 A.4.1.4 A.4.2
// expect: pass
module sub #(parameter int P = 1) (input a, output b); endmodule
interface ifc; endinterface
program prg; endprogram
checker chk (logic a); endchecker
module top;
  logic a;
  wire b;
  sub u1 (a, b);
  sub #(2) u2 (a, b);
  sub #(.P(3)) u3 (.a, .b);
  sub u4 (.*);
  sub u5 [1:0] (a, b), u6 (a, b);
  ifc i1 (); prg p1 (); chk c1 (a);
  generate
    if (1) begin : g sub u7 (a, b); end
    for (genvar i = 0; i < 2; i++) begin : h sub u8 (a, b); end
    case (1) 1: begin : k end default: begin end endcase
  endgenerate
  (* attr *) sub u9 (a, b);
endmodule
