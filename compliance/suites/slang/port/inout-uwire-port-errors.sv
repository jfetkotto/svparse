
module m(a);
    inout uwire a;
endmodule

module n(inout uwire a);
endmodule

module p({a,b});
    inout a;
    input uwire b;
endmodule

module q(a);
    inout a;
endmodule

module top;
    uwire a;
    q q1(a);
endmodule
