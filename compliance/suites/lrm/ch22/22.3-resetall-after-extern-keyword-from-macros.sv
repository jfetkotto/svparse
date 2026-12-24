// lrm: 22.3 23.5 25.9
// expect: pass
// `resetall is illegal within a design element, and neither an extern module
// declaration nor a virtual interface opens one, however its keyword is made.
`define REST ule
`define FACE face
`define EXT extern mod`REST later(input logic a);
`define VIF virtual inter`FACE bus v;
interface bus; endinterface
`EXT
`resetall
module later(input logic a);
endmodule
module user;
  `VIF
endmodule
`resetall
module top; logic a; later u(a); endmodule
