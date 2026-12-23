# Troncos

Troncos faz parte do currículo de geometria. Esta aula desenvolve a ideia em três seções, desde a figura que a define, passando pelo cálculo principal, até a interpretação.

## Cortando um Cone

Um tronco é a parte de um cone ou pirâmide que permanece depois que um corte paralelo remove o topo. As duas faces circulares são paralelas, e seus raios geralmente são escritos como R para a base maior e r para a menor. A altura h é a distância perpendicular entre as faces, não a distância inclinada ao longo do lado. Manter essas três grandezas separadas evita a maioria dos erros em problemas de tronco.

Um cone cortado por um plano paralelo à sua base produz um cone menor semelhante acima do corte. O cone removido e o cone original têm a mesma forma, então suas dimensões lineares são proporcionais. Essa semelhança é a origem de todas as fórmulas de tronco. Ela também explica por que o volume não é a média dos volumes dos dois cilindros: a área da seção transversal varia quadraticamente com a altura.

Objetos reais como baldes, cúpulas de abajur, copos e torres truncadas são troncos. A geratriz é a distância de um ponto na borda de uma base até o ponto mais próximo na borda da outra. Ela forma a hipotenusa de um triângulo retângulo cujos catetos são a altura e a diferença dos raios.

## Volume de um Tronco

O volume é V = pi h (R^2 + R r + r^2) / 3. Os três termos entre parênteses vêm da integração do quadrado do raio que varia linearmente. Quando R é igual a r, a fórmula se reduz a pi r^2 h, o volume de um cilindro. Quando r é igual a zero, ela se reduz a pi R^2 h / 3, o volume de um cone. Essas duas verificações são maneiras rápidas de detectar uma fórmula copiada com um fator faltando.

Uma maneira útil de memorizar a expressão entre parênteses é pensar em três áreas: a base maior, a base menor e a média geométrica das duas. A fórmula é a média dessas contribuições multiplicada pela altura, com o fator um terço. O termo da média geométrica R r é o mais frequentemente esquecido, e omiti-lo subestima o volume sempre que os dois raios são diferentes.

Para calcular uma resposta numérica, eleve ambos os raios ao quadrado, some o produto deles e some os quadrados, depois multiplique pela altura e por pi, e finalmente divida por três. Manter o símbolo pi até o último passo facilita os cancelamentos. Se um problema pede o volume dividido por pi, a aritmética se torna um número inteiro ou uma fração simples e a multiplicação final é desnecessária.

## Área da Superfície

A área lateral de um tronco circular é pi (R + r) l, onde l é a geratriz. As duas bases circulares contribuem com pi R^2 e pi r^2. A área total da superfície é a soma das três partes. Para um objeto aberto como uma cúpula de abajur, uma ou ambas as bases podem estar ausentes, então leia a questão com atenção antes de somá-las.

A geratriz satisfaz l^2 = h^2 + (R - r)^2. Este é o teorema de Pitágoras aplicado ao triângulo retângulo formado pela altura, pela diferença dos raios e pela geratriz. Muitos problemas de livro didático escolhem raios e alturas que formam um terno pitagórico, o que mantém a geratriz como um número inteiro. Reconhecer ternos como 3-4-5 ou 5-12-13 economiza tempo e reduz arredondamentos.

A área da superfície escala de forma diferente do volume. Dobrar todos os comprimentos multiplica as áreas por quatro e os volumes por oito. Essa distinção importa ao comparar um modelo com um objeto em tamanho real, ou ao estimar quanto de tinta e quanto de material um recipiente precisa. As fórmulas de tronco tornam a escala visível porque cada termo contém ou dois comprimentos ou três.
