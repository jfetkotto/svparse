
module t(a,b,ou);
	input a,b;
	output ou;
	reg a,b,ou;
	always @( *) begin
        ou <= a ^ b;
	end
endmodule
