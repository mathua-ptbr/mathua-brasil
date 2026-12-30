# Limitação total

## Bolas de raio épsilon

Um espaço métrico é totalmente limitado quando, para todo épsilon positivo, uma quantidade finita de bolas de raio épsilon cobre o espaço. O número de bolas pode depender de épsilon, e os centros devem estar no espaço. A limitação total é uma condição de finitude uniforme, mais forte que a limitação comum em espaços métricos gerais.

No espaço euclidiano, um conjunto limitado é totalmente limitado, pois cabe dentro de uma caixa grande que pode ser dividida em uma quantidade finita de caixas pequenas. Em um espaço de dimensão infinita, a bola unitária é limitada, mas não é totalmente limitada: nenhuma coleção finita de bolas pequenas consegue cobri-la. Essa é uma das diferenças centrais entre dimensão finita e infinita.

## Limitação total e compacidade

Para espaços métricos, a compacidade é equivalente à completude junto com a limitação total. A completude impede que as sequências escapem por meio de limites ausentes, enquanto a limitação total impede que elas se espalhem tanto que nenhuma subsequência consiga se aglomerar. Juntas, as duas condições fornecem a propriedade de Bolzano-Weierstrass.

A demonstração da ida usa a cobertura aberta por bolas de raio épsilon. A compacidade extrai uma subcobertura finita. A volta constrói uma sequência sem subsequência convergente a partir de uma falha da limitação total, ou usa uma épsilon-rede finita para construir uma subsequência de Cauchy.

## Redes finitas

Uma épsilon-rede é um conjunto finito cujas bolas de raio épsilon cobrem o espaço. A limitação total diz que existe uma épsilon-rede para todo épsilon positivo. As redes são úteis computacionalmente porque reduzem um espaço infinito a uma quantidade finita de centros, controlando o erro por épsilon.

O número de cobertura é o menor tamanho de uma épsilon-rede. Ele mede a complexidade do espaço na escala épsilon. Para um intervalo de comprimento L, o número de cobertura cresce como L dividido por épsilon, enquanto para um cubo de dimensão alta ele cresce como a razão elevada à dimensão. Esse crescimento é a origem da maldição da dimensionalidade.
