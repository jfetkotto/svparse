
module subm();
endmodule
module top();
	subm inst[3:0]();
	wire w = inst[0];

    for (genvar i = 0; i < 2; i++) begin : asdf
    end
    int i = asdf[0];
endmodule
