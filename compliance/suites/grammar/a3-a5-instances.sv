//= gates
module m; and (strong0, weak1) #(1,2) g1 (o, a, b), g2 [3:0] (p, c, d); buf (x, y, z); bufif0 #1 (o, i, c); pullup (strong1) (n); pulldown p1 (n); nmos (o, i, c); cmos (o, i, n, p); tran (a, b); tranif1 (a, b, c); endmodule
//= instantiation
module m; sub u0 (), u1 (a, , b); sub #(8, 4) u2 (.a(x), .b, .c(), .*); sub #(.W(8), .T(logic [3:0])) u3 [1:0][2] (.a(x[0])); endmodule
//= empty ordered port connections, at the end too
module m; sub u0 (p, q, ), u1 (, a), u2 (,); endmodule
//= udp
primitive u (q, c, d); output q; reg q; input c, d; initial q = 1'b0; table (01) 0 : ? : 0; r 1 : ? : 1; endtable endprimitive
//= udp ANSI
primitive u2 (output o, input a, b); table 0 0 : 0; endtable endprimitive : u2
//= generate
module m; generate for (genvar i = 0; i < 4; i++) begin : g if (i) begin : h end else if (i > 1) assign x = y; else begin end case (i) 0, 1: assign a = b; default: ; endcase end endgenerate endmodule
//= attribute instances before port connections
module m; leaf u1 ((* async *) .a(x), (* keep, mark = 1 *) .b(z), .y(o)); leaf u2 ((* a *) x, (* b *) z); endmodule
//= a generate block named before its begin
module m; case (P) 1: a: begin end default: begin end endcase if (Q) b: begin end else c: begin end for (genvar i = 0; i < 2; i++) d: begin end endmodule

//= a primitive whose ports come from the declarations in its body
extern primitive pw(o, a, b); primitive pw(.*); output o; input a, b; table 0 0 : 0; 1 1 : 1; endtable endprimitive

//= non-ANSI ref port declarations
module m(a, b, c); ref logic [3:0] a; ref var b; ref int c; endmodule

//= an extern module with a package import
extern module me import p::*; #(parameter int W = 1) (input a); extern interface ie import p::*; import q::x; (input b);

//= a conditional operator in the items of a case generate
module m; case (P) (P > 1 ? 2 : 3): a: begin end P ? (Q ? 1 : 2) : 3, {P ? 1'b1 : 1'b0}, A[(P ? 3 : 2):0]: b: begin end default: ; endcase endmodule

//= drive strength pairs and pull gate singletons
module m; assign (strong1,weak0) y=a; udp_t (strong0,weak1) u(z,a); pullup (strong1) (b); pulldown (weak0) (c); endmodule
