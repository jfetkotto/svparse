
`default_nettype none
module producer(output out); endmodule
module consumer(input in); endmodule

module top;
    producer p (.out(sig));
    consumer c (.in(sig));
endmodule
