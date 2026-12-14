
module m #(parameter int i) ();
endmodule

module n;
    m #(.i(3) m1();
    m #(.i(3)) m2();
    m (.i(3)) m3();
endmodule
