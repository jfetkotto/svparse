
module top;
    $static_assert(type(logic) == type(bit));
    $static_assert(type(logic) == type(logic));
    logic x;
    $static_assert(type(x) == type(logic));
endmodule
