
interface I;
endinterface

module m;
    I ia[1 / 0] ();
    int a = ia[3];

    for (genvar i = 0; i < 10; i /= 0) begin : arr
    end
    int b = arr[3];
endmodule
