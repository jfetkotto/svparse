
task foo(bit [31:0] a);
	$display("%x", a);
endtask: foo

task test();
	foo(32'h0e+32'h4000);
endtask: test

module m;
initial begin
	test();
end
endmodule
