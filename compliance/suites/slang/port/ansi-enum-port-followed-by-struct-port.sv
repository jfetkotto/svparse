
module top (input enum {A} p3, input struct packed {logic f;} p5,
            input enum {B} p6, input struct packed {enum {C} g;} p7);
    localparam int x = A;
    localparam int y = B;
endmodule
