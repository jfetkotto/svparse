
module m;
    typedef struct { int a; int b; } S;
    S s;
    int a, b;
    int arr[2];
    initial begin
        '{ {>>{a}}, b } = s;
        '{ a, {<<8{b}} } = arr;
        '{ a, b } = s;
        {>>{a, b}} = s;
    end
endmodule
