//= operators and precedence
module m; initial x = a + b * c ** d - -e / f % g << h >>> i < j <= k > l >= m == n != o === p !== q ==? r !=? s & t ^ u ~^ v | w && y || z -> aa <-> bb; endmodule
//= unary and conditional
module m; initial x = !a ? ~&b : c ? ^~d : ~|e + +f; endmodule
//= selects and names
module m; initial x = a[1] + b[3:0] + c[i +: 4] + d[j -: 2] + e.f.g + p::q + $unit::r + $root.top.s + this.t + super.u + c1#(8)::v; endmodule
//= concatenations
module m; initial x = {a, b} + {4{c}} + {2{d, e}}[1:0] + {<< 8 {f, g}} + {>> byte {h with [0 +: 4]}} + '{1, 2} + '{a: 1, default: 0} + t_t'{3{4}} + {}; endmodule
//= assignment pattern keys: members, simple types, constants
module m; s_t a = '{x: 1, int: 2, logic signed: 3, e_t: A, p::t: 4, default: 0}; int b [3] = '{0: 1, 1+1: 2, default: 3}; endmodule
//= casts and literals
module m; initial x = int'(a) + 8'(b) + signed'(c) + (d + e)'(f) + 'h1F + 4'sb10x1 + 12'o17 + 1.5e-3 + 10ns + '0 + 'z + "str" + null + $; endmodule
//= calls, methods and misc
module m; initial begin x = new; y = new(1, 2); z = new[4](z); w = new w; v = q.find(i) with (i > 0); u = a inside {1, [2:3], b}; t = tagged Valid 5; s = (c = d); r = f(* attr *)(1); p = $bits(logic [3:0]); o = randomize(g) with { g > 0; }; n = std::randomize(h); end endmodule
//= constraints
class c; constraint k { soft a == 1; unique {a, b}; a dist {0 := 1, [1:3] :/ 2}; b -> { c; } if (d) e; else if (f) { g; } foreach (h[i]) h[i] < 4; solve a before b; disable soft a; } endclass
//= clocking event argument of a sampled value function
module m; assert property (@(posedge clk) $changed(a, @clk) || $rose(b, @(posedge clk2)) || $past(c, 2, , @(negedge clk))); endmodule
//= randomize with a variable list
module m; initial begin void'(o.randomize() with (x, y) { x == 1; }); void'(o.randomize with () { y == 2; }); void'(o.randomize() with (v) { v > 0; }); end endmodule
//= a chain of matches in a condition
module m; initial begin if (i matches tagged Jmp .j &&& j matches tagged JmpC '{cc:.c, addr:.a} &&& c > 0) r = a; end endmodule
//= white space inside a based literal
module m; localparam int a = 8 'hff, b = 8'h ff, c = 4 'sd 9; endmodule
//= an assignment pattern typed by an integer atom
package p; parameter int A = int'{default: 1}; localparam byte B = byte'{default: 0}; endpackage
//= matches in a conditional expression
module m; assign a = t matches tagged b .* ? 1'b1 : 1'b0; assign k = t matches tagged b .w &&& (w > 3) &&& w[0] ? w : 8'd0; endmodule
//= based literal digits given by a macro
`define N 6
`define H ff
module m; localparam int a = 3'h`N, b = 8'h`H, c = 8'b `N, d = 4'd`N + 1; endmodule
//= a macro formal as the digits of a based literal
`define J(k8) {4'h1, 8'h k8}
module m; localparam [11:0] a = `J(11); endmodule
//= a replicated concatenation as an assignment pattern item
module m; bit [3:0] b [2] = '{{4{1'b1}}, {4{1'b0}}}, c [2] = '{4'd0, {2{2'b01}}}, d [2] = '{2{{4{1'b1}}}}; endmodule
//= a constant pattern in a conditional expression
module m; assign z = x matches 5 ? 0 : 2; assign w = x matches 5 &&& g ? 1 : 3; endmodule
//= a constant pattern ends at the ? in a later matches, an if and a while
module m; assign z = x matches 5 &&& y matches 6 ? 1 : 0; always_comb begin if (x matches 5 &&& a matches 6 ? 1 : 2) w = 1; while (x matches 5 ? 0 : 1) w = 2; end endmodule
//= a parenthesised conditional is still a pattern
module m; always_comb if (x matches (5 ? 1 : 2)) w = 3; endmodule
//= a void tagged pattern before a ?
module m; assign w = v matches tagged Invalid ? 1 : 0; endmodule
//= the clauses of a cond_predicate that start with an expression or follow a conditional
module m; assign z = c &&& x matches 5 ? 1 : 0; assign w = c &&& d ? 1 : 0; always_comb begin if (c &&& d) z = 1; if (c &&& x matches 5) z = 2; if (x matches 5 ? 1 : 0 &&& y matches 6) z = 3; if (x matches 5 ? 1 : 0 &&& c) z = 4; end endmodule
//= a conditional constant pattern in a case matches item
module m; always_comb case (x) matches 5 ? 1 : 2: z = 4; default: z = 5; endcase endmodule
//= a &&& predicate inside the then-branch and brackets of a conditional
module m; assign z = a ? c &&& dd ? 1 : 2 : 0; assign y = a ? (c &&& dd ? 1 : 2) : 0; assign w = a ? f(c &&& dd ? 1 : 0) : y; assign v = a ? {3'b0, c &&& dd ? 1'b1 : 1'b0} : y; assign u = x matches 5 ? (c &&& dd ? 1 : 2) : 3; always_comb if (x matches 5 &&& (c &&& dd ? 1 : 0)) z = 1; endmodule
//= a &&& predicate in the else-branch nests to the right
module m; assign z = a ? 0 : c &&& dd ? 1 : 2; assign y = a ? x : y &&& c ? 1 : 0; assign w = x matches 5 ? 1 : 0 &&& y matches 6 ? 2 : 3; always_comb if (x matches 5 ? 1 : 0 &&& y matches 6) z = 3; endmodule
//= a long &&& chain is one left-nested chain
module m; always_comb if (c &&& dd &&& x matches 5 &&& a) z = 2; endmodule
//= a &&& predicate in a constraint item and as the right operand of an implication
class k; rand int x; constraint k1 { c &&& d ? x == 1 : x == 2; } constraint k2 { y matches 5 ? x == 1 : x == 2; } constraint k3 { c &&& d ? x == 1 : x == 2 -> x > 0; } endclass
module m; assign z = c -> dd &&& a ? 1 : 2; always_comb begin if (c -> dd &&& a) z = 1; if (c &&& x matches 5) z = 2; end endmodule
//= type arguments and a cast at the start of a call
module m; localparam B = $bits(int), C = $bits(logic signed [7:0]), D = $shortrealtobits(shortreal'(1)); endmodule
