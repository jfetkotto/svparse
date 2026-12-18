
typedef struct packed { int x; int y; } point_t;

module m #(parameter point_t pt = '{0, 0});
    localparam int sum = pt.x + pt.y;
endmodule
