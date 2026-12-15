
module m1(input .P(a), .P(b)); logic a, b; endmodule
module m2(input .P(a), input P); logic a; endmodule
module m3(input P, .P(a)); logic a; endmodule
module m4(.P(x), .P(y)); input x, y; endmodule
module m5(.P(x), P); input x, P; endmodule
module m6(P, P); input P; endmodule
module m7(.P(x), .Q(x)); input x; endmodule
