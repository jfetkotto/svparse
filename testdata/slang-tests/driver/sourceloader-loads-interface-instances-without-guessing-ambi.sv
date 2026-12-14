
typedef logic data_t;
module consumer(bus_if bus, bus_if.sink explicit_bus, input data_t value);
endmodule
module top;
    bus_if bus();
    consumer dut(bus, bus, 1'b0);
endmodule
