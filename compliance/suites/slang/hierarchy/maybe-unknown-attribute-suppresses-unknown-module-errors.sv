
module top;
    // This should error - unknown module without attribute
    unknown_ip u1();

    // This should NOT error - has maybe_unknown attribute
    (* maybe_unknown *) unknown_ip2 u2();

    // This should also work with multiple attributes
    (* other_attr, maybe_unknown *) unknown_ip3 u3();
endmodule
