# Caracteres e ideais maximais

Os caracteres são os pontos do espaço de ideais maximais de uma álgebra de Banach comutativa. Por meio do teorema de Gelfand-Mazur, eles correspondem bijetivamente aos ideais maximais, e seus valores em um elemento reproduzem o seu espectro.

## Caracteres como ideais maximais e avaliação

Seja $\mathbb{A}$ uma álgebra de Banach complexa comutativa com unidade.

## Teorema

Enviar um caractere $\varphi$ ao seu núcleo define uma bijeção entre $\Delta(\mathbb{A})$ e o conjunto dos ideais maximais próprios de $\mathbb{A}$.

### Esboço da demonstração

**Esboço da demonstração:** o núcleo de um homomorfismo não nulo no corpo $\mathbb{C}$ é um ideal maximal. Reciprocamente, se $M$ é um ideal maximal, então $M$ é fechado: qualquer ideal próprio evita a bola unitária aberta em torno de 1, pois elementos de norma $<1$ são invertíveis, logo o seu fecho é um ideal próprio; a maximalidade então força o fecho a ser igual a $M$. O quociente $\mathbb{A}/M$ é, então, uma álgebra de Banach complexa com unidade que é um corpo, pois a maximalidade faz com que ele não tenha ideais próprios não nulos. Pelo teorema de Gelfand-Mazur, toda álgebra de divisão de Banach complexa com unidade é isomorfa a $\mathbb{C}$ via $\lambda1\leftrightarrow\lambda$. Compor a aplicação quociente com esse isomorfismo fornece um caractere com núcleo $M$.

## Exemplo resolvido

Para $C(X)$ com $X$ compacto de Hausdorff, os caracteres são exatamente as avaliações em pontos $x\in X$; se $X$ tem $n=12$ pontos, há 12 caracteres. Em particular, a aplicação de avaliação $x\mapsto\operatorname{ev}_x$ é uma bijeção quando $X$ é compacto de Hausdorff.

## Valores do espectro e lacunas entre caracteres

Em uma álgebra de Banach complexa comutativa com unidade, o espectro de $a$ é exatamente o conjunto dos valores $\varphi(a)$ quando $\varphi$ percorre todos os caracteres: $\sigma(a)=\{\varphi(a):\varphi\in\Delta(\mathbb{A})\}$. Isso decorre do teorema da norma da transformada de Gelfand juntamente com o fato de que $\varphi(a)\in\sigma(a)$ para todo caractere. Para uma álgebra gerada por uma matriz diagonal $A$ com autovalores $a$ e $b$, os caracteres avaliam nos dois pontos espectrais, de modo que a distância entre seus valores é $|a-b|$. Com $a=-3$ e $b=5$, a lacuna é $|-3-5|=8$. Em particular, uma álgebra de Banach comutativa gerada por um único elemento $a$ tem espaço de caracteres homeomorfo a $\sigma(a)$ quando a álgebra é natural (todos os caracteres provêm do espectro), e a transformada de Gelfand é a aplicação de avaliação no espectro. A disciplina com quantificadores importa: o alcance das igualdades é sobre todos os caracteres, não apenas sobre alguns homomorfismos selecionados.

## Relações polinomiais sob caracteres

Como um caractere é linear e multiplicativo, $\varphi(p(a))=p(\varphi(a))$ para todo polinômio $p$ com coeficientes complexos e todo $a\in\mathbb{A}$. Em particular, se $\varphi(A)=a$ e $c$ é um escalar, então $\varphi(A^2+c1)=\varphi(A)^2+c=a^2+c$. Com $a=8$ e $c=11$, o valor é $64+11=75$. De modo análogo, $\varphi(A^n)=\varphi(A)^n$ e $\varphi((A-\lambda1)B)=\varphi(A-\lambda1)\varphi(B)$. Essas identidades são a razão algébrica pela qual o espectro é invariante sob polinômios: o conjunto dos valores dos caracteres em $p(a)$ é $p$ aplicado ao conjunto dos valores dos caracteres em $a$. Elas também permitem calcular a transformada de Gelfand de funções racionais $r(a)$ nos caracteres sempre que o denominador for invertível na álgebra.

## Contraexemplo

Na álgebra $C([0,1])$, o funcional linear $I(f)=\int_0^1 f(t)\,dt$ é contínuo e unital, mas não é um caractere: para $f(t)=t$ temos $I(f^2)=\int_0^1 t^2\,dt=1/3$, enquanto $I(f)^2=(1/2)^2=1/4$. Assim, continuidade e linearidade não tornam um funcional multiplicativo. Os caracteres de $C([0,1])$ são apenas as avaliações em pontos $f\mapsto f(x)$ com $x\in[0,1]$.

### Erro comum

Pensar que todo funcional linear contínuo em uma álgebra de Banach comutativa é um caractere, ou que os caracteres são definidos apenas em álgebras de dimensão finita. A multiplicatividade é uma restrição algébrica forte; em $C(X)$ ela força o funcional a ser a avaliação em um único ponto.

## Conceitos relacionados

Esta aula se apoia na transformada de Gelfand e na teoria de Gelfand-Mazur. Ela prepara o teorema de Gelfand-Naimark, os espaços de ideais maximais e o teorema espectral para álgebras C-star comutativas.
