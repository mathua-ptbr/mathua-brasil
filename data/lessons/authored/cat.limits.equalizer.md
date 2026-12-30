# Igualadores

Um igualador é o objeto universal no qual dois morfismos paralelos se tornam iguais. Em conjuntos, é o subconjunto onde as duas funções coincidem e, em categorias de estruturas algébricas, é frequentemente um subobjeto que resolve equações. Esta aula define igualadores, apresenta exemplos modulares finitos, relaciona igualadores a monomorfismos e demonstra a propriedade universal.

## Definição e notação

Sejam $f,g:X\to Y$ morfismos paralelos em uma categoria $\mathcal{C}$. Um **igualador** de $f$ e $g$ é um objeto $E$ junto com um morfismo $e:E\to X$ tal que $f\circ e=g\circ e$ e, para todo morfismo $h:Z\to X$ com $f\circ h=g\circ h$, existe um único morfismo $u:Z\to E$ com $e\circ u=h$.

## Igualadores como soluções de equações

Na categoria dos conjuntos, o igualador de $f,g:X\to Y$ é o subconjunto $E=\{x\in X:f(x)=g(x)\}$ com a aplicação de inclusão. Nos resíduos módulo $n$, defina $f(x)=x$ e $g(x)=a x$. O igualador consiste nas soluções de $(a-1)x\equiv0\pmod n$, cujo número é $\gcd(a-1,n)$. Por exemplo, com $n=12$ e $a=4$, o igualador tem $\gcd(3,12)=3$ elementos, a saber, $x=0,4,8$.

## Igualadores são monomorfismos

O morfismo igualador $e:E\to X$ é sempre um monomorfismo. Se $e\circ u=e\circ v$, então $u$ e $v$ são ambas fatorações do mesmo cone através de $E$ e a unicidade na propriedade universal dá $u=v$. Na categoria dos conjuntos finitos, as inclusões igualadoras são monomorfismos e o número de monomorfismos de um conjunto de $a$ elementos para um conjunto de $b$ elementos é o fatorial decrescente $b(b-1)\cdots(b-a+1)$.

## Igualadores módulo inteiros

Uma segunda família modular toma $f(x)=d x$ e $g(x)=0$ em $\mathbb{Z}/n\mathbb{Z}$. O igualador é o conjunto das soluções de $d x\equiv0\pmod n$, que novamente tem $\gcd(d,n)$ elementos. Para $n=18$ e $d=4$, a contagem é $\gcd(4,18)=2$, os resíduos 0 e 9. O igualador é o núcleo da multiplicação por $d$ quando a categoria é a dos grupos abelianos ou módulos.

## Teorema e esboço de demonstração

**Teorema.** O igualador $e:E\to X$ de $f,g:X\to Y$ é único a menos de isomorfismo único e é um monomorfismo. Em uma categoria com produtos finitos, produtos e igualadores juntos bastam para construir todos os limites finitos.

- Demonstração. Unicidade: se $(E,e)$ e $(E',e')$ são igualadores, a propriedade universal de $E$ aplicada a $e':E'\to X$ dá um único $u:E'\to E$ com $e\circ u=e'$ e a propriedade de $E'$ dá um único $v:E\to E'$ com $e'\circ v=e$. Então $e\circ(u\circ v)=e$ e $e'\circ(v\circ u)=e'$ e a unicidade das fatorações através dos igualadores dá $u\circ v=1_E$ e $v\circ u=1_{E'}$. Para a monicidade, se $e\circ u=e\circ v:Z\to X$, então tanto $u$ quanto $v$ são morfismos em $E$ cuja composição com $e$ é igual ao mesmo $h$, logo, por unicidade, $u=v$.

## Exemplo resolvido

Em $\mathbb{Z}/12\mathbb{Z}$, sejam $f(x)=x$ e $g(x)=4x$. O igualador consiste nos $x$ com $3x\equiv0\pmod{12}$, que são 0,4,8, portanto tem 3 elementos. Para $f(x)=6x$ e $g(x)=0$ em $\mathbb{Z}/15\mathbb{Z}$, o igualador tem $\gcd(6,15)=3$ elementos. A inclusão igualadora é um monomorfismo e o número de monomorfismos de um conjunto de 2 elementos para um conjunto de 5 elementos é $5\cdot4=20$.

## Contraexemplo e erro comum

Igualadores não precisam ser epimorfismos. Na categoria dos grupos abelianos, o igualador da aplicação identidade e da aplicação negação em $\mathbb{Z}$ é a inclusão $\{0\}\to\mathbb{Z}$, que não é um epimorfismo, pois a aplicação quociente $\mathbb{Z}\to\mathbb{Z}/2\mathbb{Z}$ e a aplicação nula $\mathbb{Z}\to\mathbb{Z}/2\mathbb{Z}$ coincidem em $\{0\}$, mas diferem em 1. Assim, um igualador pode ser um monomorfismo próprio com conúcleo não trivial.

### Erro comum

Um erro comum é confundir o igualador de $f$ e $g$ com a interseção deles quando $f$ e $g$ têm domínios diferentes. Igualadores exigem um par paralelo com o mesmo domínio e contradomínio. Quando as aplicações têm alvos diferentes, a noção análoga é um pullback após formar um alvo comum.

## Conceitos relacionados

Esta aula se apoia em propriedades universais e monomorfismos. Ela conduz a coigualadores por dualidade, pullbacks, núcleos em categorias abelianas e limites de diagramas gerais.
