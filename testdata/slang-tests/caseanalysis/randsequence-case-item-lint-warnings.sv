
typedef enum logic [1:0] {A, B, C} e_t;
module m(input e_t e, input logic [3:0] a);
    initial begin
        randsequence(main)
            main: case (a) 4'b1x00: x; 4'd1: x; 4'd1: y; default: x; endcase;
            x: {};
            y: {};
        endsequence
        randsequence(main)
            main: case (e) A: x; endcase
                | case (e) A: x; default: x; endcase
                | case (e) A, B, C: x; endcase;
            x: {};
        endsequence
    end
endmodule
