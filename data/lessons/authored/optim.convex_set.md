# Conjuntos convexos

Um conjunto é convexo quando o segmento entre dois quaisquer de seus pontos permanece dentro dele. A definição é curta, e é a propriedade que torna a otimização tratável, porque um conjunto viável convexo somado a um objetivo convexo descarta o segundo vale. Testar a convexidade é, portanto, uma verificação de rotina em um modelo, não um tópico avançado.

## Testando uma combinação

Tome dois pontos do conjunto e um peso entre zero e um, depois forme a combinação ponderada. O conjunto é convexo quando a combinação está no conjunto para toda escolha desse tipo. Um único par cujo segmento sai do conjunto refuta a convexidade, então um contraexemplo é o teste eficiente. Uma prova precisa de um argumento que cubra todos os pares, geralmente mostrando que o conjunto é uma interseção de semiespaços ou um conjunto de subnível de uma função convexa.

## Retas separadoras

Quando um ponto está fora de um conjunto convexo fechado, uma reta separa os dois, com o conjunto de um lado e o ponto do outro. A reta separadora é útil porque transforma uma questão de pertinência em uma única inequação linear. Para um polígono, a reta pode ser escolhida ao longo de uma aresta violada, e a distância do ponto até essa aresta mede o quão fora o ponto está.

## Convexidade a partir de uma descrição

Várias descrições são imediatamente convexas. Um semiespaço é convexo. Uma interseção de conjuntos convexos é convexa. Uma bola, uma caixa e um simplex são convexos. Uma união de dois discos disjuntos não é, e um conjunto com um furo não é, porque um segmento pode atravessar a lacuna. Ler uma descrição em busca de uniões e furos é a maneira mais rápida de decidir os casos comuns.

A convexidade é o que autoriza um certificado local a ser global. Verificá-la cedo diz ao modelador se um método rápido é válido ou se o problema exige uma busca global.
