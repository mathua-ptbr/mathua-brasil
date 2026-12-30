# Tamanhos de passo por coordenada

Uma única taxa global precisa acomodar o maior gradiente em qualquer coordenada. Taxas por coordenada permitem que cada coordenada se mova em sua própria escala.

## O escalonamento diagonal

Cada coordenada divide seu gradiente por uma estatística específica da coordenada, geralmente uma raiz da média dos quadrados. O passo resultante é invariante a uma reescalagem das características daquela coordenada.

## O número de condição

O escalonamento diagonal melhora o número de condição efetivo quando a matriz hessiana é dominada por sua diagonal. Ele não consegue corrigir a rotação, em que a grande curvatura está fora da diagonal.

## O custo

O método armazena uma estatística por coordenada, o que é da mesma ordem que os parâmetros. A aritmética por passo é linear, então o custo adicional é pequeno em comparação com o próprio gradiente.

Para verificar seu entendimento, escale cada coordenada, melhore o caso diagonal e armazene uma estatística.

O escalonamento por coordenada é a razão pela qual os métodos adaptativos funcionam bem em características esparsas, em que a maioria das coordenadas é atualizada raramente e uma taxa global seria definida pelas poucas coordenadas densas.
