# Mínimos locais e globais

Um mínimo local supera todo ponto viável próximo, enquanto um mínimo global supera todo ponto viável. Os dois coincidem para problemas convexos e podem diferir acentuadamente caso contrário. A maioria dos algoritmos só consegue certificar comportamento local, então saber qual afirmação um método sustenta faz parte de interpretar sua saída.

## Comparando valores

Para comparar dois candidatos, calcule o valor da função objetivo em cada um e ordene os números. Isso decide qual é menor, mas não qual é global, pois um terceiro ponto pode ser ainda menor. A comparação continua sendo a operação básica por trás de todo branch and bound e de toda busca em grade, em que um limitante fornece a garantia que falta.

## Identificando um mínimo global

Um mínimo global é certificado ou por um argumento que cobre todo o conjunto viável, ou por um limitante exaustivo. Para uma função objetivo convexa sobre um conjunto convexo, qualquer ponto estacionário é global. Para um conjunto finito de candidatos, o menor valor calculado é global por exaustão. Sem uma dessas duas estruturas, um ponto calculado é um candidato e deve ser descrito como tal.

## Local versus global

Um ponto pode ser localmente mínimo e não ser globalmente mínimo, e a imagem padrão é uma paisagem com dois vales de profundidades diferentes. A informação local, um gradiente e uma hessiana, não consegue enxergar o outro vale. Métodos que escapam usam reinicializações, perturbações aleatórias ou um limitante global, e cada uma dessas escolhas é uma afirmação sobre como a busca cobre o espaço, e não sobre a condição local.

A distinção decide o que um resultado significa. Relatar um mínimo local como o mínimo é uma afirmação de modelagem de que a função objetivo tem um único vale, e essa afirmação precisa de justificativa própria.
