
module top;
    logic c, d;
    property p(logic i, foo = 1);
	    ##1 c ##1 d ##1 i;  // may be legal or not - depends on value of `i`
    endproperty

    assert property (p (0, 0));  // illegal
    assert property (p (1, 0));  // legal
endmodule
