
module n(input logic a, output logic b, inout logic c);
endmodule

module m;
    // a omitted: UnconnectedInputPort
    // .b() and .c() explicitly connected to nothing: output/inout warnings
    n n1(.b(), .c());
endmodule
