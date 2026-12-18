
module n(input logic a, input logic b = 1, output logic c, inout logic d);
endmodule

module m;
    // .a() warns: input, no default
    // .b() warns with note: input, has default
    // .c() warns: output
    // .d() warns: inout
    n n1(.a(), .b(), .c(), .d());
endmodule
