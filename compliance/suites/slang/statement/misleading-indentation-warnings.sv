
module m;
    bit x;
    int y;
    initial begin
        // if: warn when next stmt is at same column as body
        if (x)
            y = 1;
            y = 2;

        // if+else: warn when next stmt is at same column as else body
        if (x)
            y = 1;
        else
            y = 2;
            y = 3;

        // while: warn
        while (x)
            y = 1;
            y = 2;

        // for: warn
        for (int i = 0; i < 10; i++)
            y = i;
            y = 0;

        // No warning: next statement at different column
        if (x)
            y = 1;
         y = 2;

        // No warning: body uses begin/end
        if (x) begin
            y = 1;
        end
        y = 2;

        // Warn: body and next stmt on same line (but body is on a new line from keyword)
        if (x)
            y = 1; y = 2;

        // No warning: body and next stmt are on the same line as keyword
        if (x) y = 1; y = 2;

        // Warn with block comment + whitespace
        if (x)
            y = 1; /* foo
        */  y = 2;
    end
endmodule
