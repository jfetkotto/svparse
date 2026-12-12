// lrm: 5.12
// expect: pass
// An attribute is "(* name [= value] {, name [= value]} *)". Without a value
// it is 1. It may precede a module, port, item, statement, operator or
// instance.
(* keep *)
module m (
  (* port_attr = "p" *) input logic a,
  (* x, y = 2 *) output logic b
);
  (* synthesis, full_case *) logic c;
  (* dont_touch = 1 *) wire d;
  (* inst_attr *) n u (.a(a), .b(c));
  always_comb begin
    (* attr *) if (a) b = 1'b1; else b = 1'b0;
  end
  assign d = a + (* opt *) c;
  (* net_attr *) assign d = a;
endmodule
module n (input logic a, output logic b);
  assign b = a;
endmodule
