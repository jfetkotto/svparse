
typedef struct packed {
    logic f0, f1, f2, f3, f4, f5, f6, f7, f8, f9;
} s_t;
typedef enum logic [0:19] { A, B } ea_t;

module m(output logic [7:0] mem [4096], output logic [15:0] exact, output s_t s,
         output int i, output ea_t ea);
    for (genvar j = 0; j < 4096; j += 2) begin : g
        assign mem[j] = 0;
    end
    for (genvar j = 0; j < 16; j += 2) begin : h
        assign exact[j] = 0;
    end
    assign s.f0 = 0;
    for (genvar j = 0; j < 32; j += 2) begin : k
        assign i[j] = 0;
    end
    for (genvar j = 0; j < 20; j += 2) begin : l
        assign ea[j] = 0;
    end
endmodule
