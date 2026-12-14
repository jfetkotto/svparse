
module top;
    m asdf();
endmodule

module m;
    localparam int foo = 12;

    struct packed { logic [4:1] a, b; } bar;

    $static_assert(foo < $bits(bar));
    $static_assert(foo & 0, "Stuff %0d", foo / 2);
    $static_assert(foo != 0, "Stuff Stuff %0d", foo / 2);
    $static_assert(bar > 0);

    initial begin
        $static_assert(foo > $bits(bar));
        $static_assert((foo < $bits(bar)));
    end
endmodule
