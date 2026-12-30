# O teorema de Hahn-Banach

Hahn-Banach estende um funcional limitado de um subespaço para o espaço todo sem aumentar sua cota. É a principal ferramenta de existência para funcionais lineares.

## Extensão de funcionais

Seja \(f\) linear em um subespaço \(M\) de um espaço vetorial real e seja \(p\) uma seminorma com \(f(x) \le p(x)\) em \(M\). Então \(f\) se estende a \(F\) no espaço todo com \(F \le p\) em todos os pontos. Em \(M = \{(x,0)\}\) em \(\mathbb{R}^2\), tome \(f(x,0) = 3x\) e \(p(x,y) = 4\sqrt{x^2+y^2}\). A cota vale, pois \(3|x| \le 4|x|\), e \(F(x,y) = 3x\) a estende.

## A forma dominada

A dominação é o que mantém a extensão limitada. Um funcional limitado por \(L\|x\|\) em \(M\) se estende com a mesma cota \(L\). A extensão geralmente não é única: em \(\mathbb{R}^2\), os funcionais \(3x + cy\) todos estendem \(f\) e todos respeitam a cota quando \(|c| \le \sqrt{7}\).

## Separação

Um ponto fora de um subespaço fechado pode ser separado dele. Se \(x_0 \notin M\) e \(M\) é fechado, existe um funcional que se anula em \(M\) com \(F(x_0) = 1\). Esta é a forma geométrica, e é o que prova que um vetor não nulo tem um funcional não nulo que o detecta.

Hahn-Banach constrói um funcional a partir de dados locais, e a cota pela seminorma é a única restrição que a extensão deve respeitar.
