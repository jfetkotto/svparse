//= continuous assignment
module m; assign a = b, c[1] = d; assign (pull1, pull0) #5 {e, f} = g; endmodule
//= procedural blocks
module m; initial x = 0; final $display; always #5 clk = ~clk; always @* y = x; always_comb begin : blk y = x; end : blk always_ff @(posedge clk or negedge rst_n, a iff en) q <= d; always_latch if (en) q <= d; endmodule
//= assignments
module m; initial begin a = #1 b; c <= @(posedge clk) d; e <= repeat (2) @(f) g; h += 1; i <<<= 2; j++; --k; {l, m} = n; assign o = p; deassign o; force q = r; release q; end endmodule
//= blocks
module m; initial begin fork : f int a; #1; join : f fork join_any fork join_none lbl: begin end end endmodule
//= conditionals
module m; initial begin if (a) ; else if (b) x = 1; else x = 2; unique if (c) ; priority case (d) 1, 2: ; default ; endcase unique0 casez (e) 4'b1??? : ; endcase casex (f) default: ; endcase case (g) inside [1:2], 3: ; endcase case (h) matches tagged A .v : ; tagged B &&& v > 0 : ; endcase randcase 1: ; 2: x = 1; endcase if (i matches tagged C '{.p, .*} &&& p) ; end endmodule
//= loops and jumps
module m; initial begin for (int i = 0, j = 1; i < 8; i++, j += 2) ; for (;;) break; foreach (a[i, , k]) continue; while (x) ; do ; while (y); repeat (3) ; forever return; end endmodule
//= timing and events
module m; initial begin #10 a = 1; #1.5ns; #(1:2:3); @(posedge a iff b or c) ; @* ; @(*) ; @( *) ; @( * ) ; @ev; wait (x) y = 1; wait fork; wait_order (a, b) s = 1; else s = 0; -> ev; ->> #1 ev2; disable fork; disable blk; end endmodule
//= calls and assertions
module m; initial begin f(); obj.m(.a(1), .b()); void'(g(2)); $display("%0d", $time); assert (a) else $error; assume #0 (b); cover final (c) $info; expect (@(posedge clk) a ##1 b) ; a1: assert (d); end endmodule
//= event, clocked and property expressions as actual arguments
module m; property p(x, ev, y); @(ev) x |-> y; endproperty a1: assert property (p(a, posedge clk, b)); a2: assert property (p(a, negedge c or posedge d, b)); chk u(p(a, posedge clk, c), @(posedge clk) a ##1 b, .q(a |-> b)); endmodule
//= an immediate assertion after an event or delay control without parentheses
module m; always @* assert (o == i); always @clk assume (o); always #5 cover (o); endmodule
//= a delay followed by an unsized literal
module m; initial begin dat = #1 'h00010203; dat = # 100 'b0; dat = #100'b0; dat = #2 8 'h4; end endmodule
//= property and sequence actual arguments that start with an operator
module m; a1: assert property (p(not a)); a2: assert property (p(##1 a, nexttime b, s_eventually c, first_match(a ##1 b))); chk u(not a, ##1 b); endmodule
//= an event expression as a sequence actual argument
module m; cover property (s(((a iff b) or negedge clk))); cover property (s((posedge clk iff a or edge clk, a iff b, negedge clk))); endmodule
//= an immediate assertion in the action block of a concurrent assertion
module m; assert property (@(posedge clk) a) assert (a); else assert (!a); cover property (@(posedge clk) a) assert (b); endmodule
//= a let declaration in a block and in a subroutine body
module m; function int f(int x); let t(y) = y + y; return t(x); endfunction initial begin let k = 1; let inc(z) = z + 1; r = inc(k); end endmodule
//= a const ref argument declared in a subroutine body
module m; function void f; const ref int a; $display(a); endfunction task t; const ref int b, c; endtask endmodule
//= prototype arguments without a name
class C; extern function void f(logic, logic [3:0], ref byte); extern task t(input int, output logic [7:0]); endclass
//= a dist in an assertion expression
module m; assume property (@(posedge clk) req dist {0 := 40, 1 := 60}); sequence s; a dist {[0:3] :/ 2} throughout b; endsequence endmodule
//= an enum, struct or union type declared in a for initialisation
module m; initial for (enum {A, B} f = A; f != B; f = B) ; initial for (struct packed {bit a;} s = 1'b1, t = 1'b0; s != t; s = t) ; initial for (var enum {C, D} g = C, h = D; g != h; g = h) ; endmodule
//= var after ref static, and var alone, in a subroutine argument list
module m; function automatic void f(ref static var int x); endfunction function automatic void g(ref static bit a, var r); endfunction task automatic t(const ref static var int x, var y); endtask endmodule
