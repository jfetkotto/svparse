
extern module m1;
extern primitive m1(a, b);

extern primitive p1(a, b);
extern module p1;

module p1; endmodule

primitive m1(output a, input b);
    table 0:0; endtable
endprimitive
