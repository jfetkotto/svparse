
module m;
    logic [0:7] mem[0:3];
    logic [0:7] in;
    logic [0:3] out;
    logic [7:0] memBadOrder1[0:3];
    logic [0:7] memBadOrder2[3:0];
    string      memString[0:3];
    logic [7:0] inBadOrder;
    logic [3:0] outBadOrder;
    int i;
    real r;
    logic a;
    wire [0:3] w;
    const logic [0:3] cv = 0;

    initial begin
        $async$and$plane(mem, in, out);
        $sync$and$array(mem, in, out, r);         // Too many arguments
        $sync$or$array(a, in, out);               // Bad mem type
        $async$nand$plane(memString, in, out);    // Bad mem type
        $sync$nor$array(mem, i, out);             // Bad input type
        $async$and$plane(mem, in, r);             // Bad output type
        $sync$or$array(memBadOrder1, in, out);    // Bad mem bit ordering
        $async$nand$plane(memBadOrder2, in, out); // Bad mem bit ordering
        $sync$nor$array(mem, inBadOrder, out);    // Bad input bit ordering
        $async$and$plane(mem, in, outBadOrder);   // Bad output bit ordering
        $async$and$array(mem, in, w);             // Output must be a variable
        $async$and$array(mem, in, cv);            // Output must be a variable
        $async$and$array(mem, in, out ^ out);     // Output must be a variable
    end
endmodule

module async_array(a1,a2,a3,a4,a5,a6,a7,b1,b2,b3);
    input a1, a2, a3, a4, a5, a6, a7;
    output b1, b2, b3;
    logic [1:7] mem[1:3]; // memory declaration for array personality
    logic b1, b2, b3;
    initial begin
        // set up the personality from the file array.dat
        $readmemb("array.dat", mem);
        // set up an asynchronous logic array with the input
        // and output terms expressed as concatenations
        $async$and$array(mem,{a1,a2,a3,a4,a5,a6,a7},{b1,b2,b3});
    end
endmodule
