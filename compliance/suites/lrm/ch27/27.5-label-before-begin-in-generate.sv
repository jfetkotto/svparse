// lrm: 27.5
// expect: pass
// A generate block may be named before its begin (generate_block in Annex
// A.4.1.3), in an if, an else, a case item and a loop alike.
module m #(parameter int P = 1);
  wire x, y, z;
  case (P)
    1: a: begin wire w; end
    2: b: begin wire w; end
    default: c: begin wire w; end
  endcase
  if (P == 1) d: begin wire q; end else e: begin wire q; end
  for (genvar i = 0; i < 2; i++) f: begin wire t; end
  assign x = a.w;
  assign y = d.q;
  assign z = f[0].t;
endmodule
