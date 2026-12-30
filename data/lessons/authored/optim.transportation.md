# O problema de transporte

O problema de transporte move mercadorias de origens com ofertas para destinos com demandas a custo mínimo. Sua matriz de restrições tem uma estrutura especial, uma linha por origem e uma coluna por destino, e uma solução básica viável tem uma rota positiva a menos do que o número de linhas mais colunas.

## Balanceando uma tabela

Some as ofertas e as demandas. Se forem diferentes, adicione uma origem ou destino fictício com a diferença e custos zero. Uma instância balanceada tem totais iguais e um fluxo viável. Sem o balanceamento, as restrições são inconsistentes ou um destino fica sem atendimento.

## Encontrando uma solução básica

A regra do canto noroeste preenche a tabela a partir do canto superior esquerdo, avançando para a direita ou para baixo à medida que uma oferta ou demanda se esgota. Ela produz uma solução básica viável com o número exigido de entradas positivas. Outras regras, como a do custo mínimo, produzem um ponto de partida mais barato, mas a mesma estrutura.

## Calculando um custo

Multiplique cada quantidade transportada pelo seu custo unitário e some. O custo é o que a função objetivo mede, e uma melhoria proposta só é aceita quando o total recalculado é menor. A aritmética é uma verificação do roteamento, não um substituto para o teste de otimalidade.

O transporte é o programa linear estruturado canônico. Sua tabela é um modelo compacto, e suas soluções básicas têm uma regra de contagem que torna viável o cálculo manual.
