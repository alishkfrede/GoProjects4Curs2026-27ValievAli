import ForceGraph2D from 'react-force-graph-2d';

const GraphView = ({ data }) => {
  // data должно быть вида { nodes: [{id: '1'}], links: [{source: '1', target: '2'}] }
  
  return (
    <div className="graph-container">
      <ForceGraph2D
        graphData={data}
        nodeLabel="id"
        nodeColor={() => '#a882ff'}
        linkColor={() => '#555'}
        backgroundColor="#1e1e1e"
      />
    </div>
  );
};

export default GraphView;