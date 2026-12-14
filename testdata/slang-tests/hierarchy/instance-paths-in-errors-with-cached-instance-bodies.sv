
module leaf #(parameter p = 0);
    localparam string s = p;
endmodule

module top;
    leaf a ();
    leaf b ();
    leaf #("abc") c ();
    leaf d ();
endmodule
