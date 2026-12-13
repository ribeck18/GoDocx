# Notes 


## Ideas

### Run Modifications
For runs, when the run is created, it should hold all of the bytes, then it can have a map of all of the different properties and texts the key can be the name ('text', 'prop_b', 'prop_i', etc.) then the value you could be an array with the start and end positions.

Another way to do this could be to have the start pos be the key since that is garunteed to be unique. This would avoid overwriting existing bytes.

Actualy I don't think this would work becuase when the bytes are editied, then you would have to recount everything else.


Okay I think the better way to handle this is to keep all the original bytes 
