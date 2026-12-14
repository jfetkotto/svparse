
module m;
    logic [3:0] a;
    bit [3:0] b;
    int i;
    int arr[4];
    real r;
    logic c;

    always_comb begin
        c = i == i;
        c = a != a;
        c = a < a;
        c = a === a;
        c = a !=? a;
        c = b >= b;
        c = arr[i] == arr[i];

        // None of these warn.
        c = a == a;
        c = a <= a;
        c = r == r;
        c = $random == $random;
        c = arr[i] == arr[i + 1];
    end
endmodule
