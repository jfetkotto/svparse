
module m(
    plain_if bus,
    explicit_if.mp explicit_bus,
    input some_type value,
    input var var_type other,
    input types_pkg::type_t scoped,
    input logic clk,
    inherited,
    interface generic_bus
);
endmodule
module non_ansi(value, bus);
    input old_type value;
    legacy_if.sink bus;
endmodule
