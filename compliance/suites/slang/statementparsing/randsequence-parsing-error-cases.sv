
module rand_sequence1();
  initial begin
    randsequence()
        foo: case(x) default: a; default: b; endcase;
        baz: rand join;
        baz: rand join a;
        bar: rand join a if (1) a else b;
    endsequence

	randsequence( bin_op )
  end
endmodule
