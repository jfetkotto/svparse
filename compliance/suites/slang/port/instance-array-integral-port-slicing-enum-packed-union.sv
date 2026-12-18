
typedef enum logic [1:0] { A, B, C, D } en_t;
typedef union packed { logic [1:0] v; en_t e; } un_t;

module sub (input wire iv, output wire ov);
    assign ov = iv;
endmodule

module top_enum (input en_t iv, output logic [1:0] ov);
    sub u [1:0] (.iv(iv), .ov(ov));
endmodule

module top_union (input un_t iv, output logic [1:0] ov);
    sub u [1:0] (.iv(iv), .ov(ov));
endmodule
