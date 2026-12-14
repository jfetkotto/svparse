
module subm(input h);
endmodule

module top();
	wire g [1:0];
	subm inst[2:3](.h(g));
endmodule
