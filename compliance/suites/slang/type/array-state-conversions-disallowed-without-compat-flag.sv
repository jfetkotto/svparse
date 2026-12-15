
module m;
    task automatic read_counters(output logic [63:0] values[32]);
    endtask

    bit [63:0] counters[32];
    logic [3:0] la[2];
    bit [3:0] ba[2];
    initial begin
        read_counters(counters);
        ba = la;
    end
endmodule
