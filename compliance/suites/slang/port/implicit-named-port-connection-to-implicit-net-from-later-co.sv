
module child(input wire source, input wire value);
endmodule

module top;
    child c1(.value, .source(value));              // Error, value declared after .value
    child c2(.source(v2), .value(v2), .*);         // Fine, not a .name connection
    child c3(.source(value3), .value(), .*);       // Fine
    child c4(.*, .source(value4));                 // Fine, .* can be anywhere
    child c5(.value(), .source(s5)), c6(.source(s6), .value(s5));
endmodule
