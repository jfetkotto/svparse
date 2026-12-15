
module top;
  typedef struct packed {
    bit [5:0] c;
    bit [0:0] b;
    bit [1:0] p;
  } ps;

  class c1;
    ps da1[$];
  endclass

  class c2;
    static local c2 m_self;
    c1 da2[$];
    static function c2 self();
      return m_self;
    endfunction: self
  endclass

  task t;
    ps da3[$];
    foreach(c2::self().da2[t_id]) begin
      da3 = {da3, c2::self().da2[t_id].da1};
    end
  endtask

  typedef int Arr[4];
  function automatic Arr get_arr(); endfunction
  initial begin
    foreach (get_arr()[i]) begin end
  end
endmodule
