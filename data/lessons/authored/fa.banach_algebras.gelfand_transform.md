# Transformada de Gelfand

A transformada de Gelfand representa uma álgebra de Banach comutativa com unidade como funções contínuas sobre seu espaço de caracteres. É um homomorfismo de álgebras contrativo cuja norma é igual ao raio espectral e cujo núcleo é o radical da álgebra.

## Caracteres e a transformada de Gelfand

Seja $\mathbb{A}$ uma álgebra de Banach complexa comutativa com unidade e identidade 1. Um **caractere** é um homomorfismo de álgebras não nulo $\varphi:\mathbb{A}\to\mathbb{C}$, de modo que $\varphi(ab)=\varphi(a)\varphi(b)$ e $\varphi(\alpha a+\beta b)=\alpha\varphi(a)+\beta\varphi(b)$. Todo caractere satisfaz $\varphi(1)=1$ e $\|\varphi\|=1$: se $|\varphi(a)|>\|a\|$, então $1-a/\varphi(a)$ é invertível pela série de Neumann, enquanto $\varphi(1-a/\varphi(a))=0$, o que é impossível para um homomorfismo com unidade. O **espaço de ideais maximais** é $\Delta(\mathbb{A})=\{\varphi\text{ caractere}\}$ com a topologia fraca-estrela herdada do dual algébrico. A **transformada de Gelfand** é $\Gamma:\mathbb{A}\to C(\Delta(\mathbb{A}))$, $\Gamma(a)(\varphi)=\varphi(a)$. É um homomorfismo de álgebras com unidade e é contrativa: $\|\Gamma(a)\|_\infty\le\|a\|$. Para $\mathbb{A}=\mathbb{C}^3$ os caracteres são as três avaliações nas coordenadas; o elemento $(13,8,-12)$ tem valor da transformada de Gelfand igual a 13 no caractere da primeira coordenada.

## Teorema

Em uma álgebra de Banach complexa comutativa com unidade, $\|\Gamma(a)\|_\infty=\sup_{\varphi\in\Delta(\mathbb{A})}|\varphi(a)|=\rho(a)$ para todo $a\in\mathbb{A}$.

## Norma da transformada de Gelfand e raio espectral

### Esboço da demonstração

**Esboço da demonstração:** para qualquer caractere $\varphi$, o valor $\varphi(a)$ pertence a $\sigma(a)$. De fato, tomando $\lambda=\varphi(a)$, o elemento $a-\lambda1$ é levado em 0 e não pode ser invertível, pois um caractere envia um elemento invertível a um escalar não nulo. Logo $|\varphi(a)|\le\rho(a)$. Reciprocamente, para todo $\lambda\in\sigma(a)$ o elemento $a-\lambda1$ não é invertível, de modo que gera um ideal próprio contido em um ideal maximal $M$; em uma álgebra de Banach comutativa com unidade, $M$ é fechado e $\mathbb{A}/M\cong\mathbb{C}$ pelo teorema de Gelfand-Mazur, produzindo um caractere $\varphi$ com $\ker\varphi=M$ e $\varphi(a)=\lambda$. Portanto, o supremo de $|\varphi(a)|$ sobre os caracteres é igual a $\rho(a)$.

## Exemplo resolvido

Para o elemento $(8,14,-8)\in\mathbb{C}^3$ a norma é $\max(8,14,8)=14$.

## Radical e exemplos de dimensão finita

O núcleo da transformada de Gelfand é o **radical** $\operatorname{rad}(\mathbb{A})=\bigcap_{\varphi\in\Delta(\mathbb{A})}\ker\varphi$, igual ao conjunto dos elementos com $\rho(a)=0$ no caso comutativo. Na álgebra de dimensão finita $\mathbb{A}=\mathbb{C}[x]/(x^n)$ de dimensão $n$, o elemento $x$ é nilpotente: $x^n=0$. Qualquer caractere $\varphi$ satisfaz $\varphi(x)^n=\varphi(x^n)=0$, logo $\varphi(x)=0$; portanto, o único caractere é a avaliação em 0 e $\Gamma(p)$ é o termo constante de $p$. O núcleo é o ideal $(x)$ gerado por $x,x^2,\dots,x^{n-1}$, que tem dimensão $n-1$. Para $n=59$ o radical tem dimensão 58. Essa álgebra é local: todo elemento com termo constante nulo é nilpotente, enquanto elementos com termo constante não nulo são invertíveis pela série de Neumann, de modo que o ideal $(x)$ é o único ideal maximal.

## Contraexemplo

Na álgebra não comutativa $M_2(\mathbb{C})$ não existem homomorfismos de álgebras não nulos para $\mathbb{C}$. O núcleo de tal homomorfismo seria um ideal bilateral próprio, mas os únicos ideais bilaterais de $M_2(\mathbb{C})$ são 0 e a álgebra inteira. Um homomorfismo não nulo com núcleo zero seria injetivo, o que é impossível por razões de dimensão. Portanto, $\Delta(M_2(\mathbb{C}))$ é vazio e a transformada de Gelfand é a aplicação nula, mostrando que a transformada de Gelfand não captura o espectro de uma álgebra de Banach não comutativa.

### Erro comum

Pensar que a transformada de Gelfand é isométrica para toda álgebra de Banach comutativa. A desigualdade de normas $\|\Gamma(a)\|_\infty\le\|a\|$ pode ser estrita para álgebras de Banach comutativas gerais; a igualdade entre o raio espectral e a norma vem da identidade C-estrela, não apenas da comutatividade. Além disso, não confunda o radical com o conjunto dos elementos nilpotentes em dimensão infinita.

## Conceitos relacionados

Esta aula se apoia em Espectro de um elemento, Fórmula do raio espectral e Álgebras de Banach. Ela prepara Caracteres e ideais maximais, Teorema de Gelfand-Naimark e o cálculo funcional em álgebras comutativas.
