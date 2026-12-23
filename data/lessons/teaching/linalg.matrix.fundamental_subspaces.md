# Os Quatro Subespaços Fundamentais

Toda matriz $A$ com $m$ linhas e $n$ colunas determina quatro subespaços. Dois vivem em $\mathbb{R}^n$ e dois vivem em $\mathbb{R}^m$. Suas dimensões são fixadas pelo posto, de modo que descrevem uma matriz de forma mais completa do que suas entradas.

## Espaço Coluna e Núcleo

O espaço coluna é o subespaço gerado pelas colunas de $A$. Ele consiste em todo vetor $b$ para o qual $Ax = b$ tem solução, e sua dimensão é o posto $r$.

O núcleo é o conjunto dos vetores $x$ com $Ax = 0$. Sua dimensão é a nulidade $n - r$. O escalonamento identifica as colunas pivô, que formam uma base do espaço coluna, e as variáveis livres, que parametrizam o núcleo.

## Espaço Linha e Núcleo à Esquerda

O espaço linha é o subespaço gerado pelas linhas de $A$. As operações elementares sobre linhas não o alteram, então as linhas não nulas de uma forma escalonada fornecem uma base. Sua dimensão também é $r$.

O núcleo à esquerda é o conjunto dos vetores $y$ com $A^T y = 0$. Ele é o núcleo de $A^T$, então sua dimensão é $m - r$. Ele registra as dependências lineares entre as linhas de $A$.

## Dimensões dos Quatro Subespaços

As quatro dimensões são $r$, $n - r$, $r$ e $m - r$. O espaço coluna e o espaço linha têm a mesma dimensão, o posto. O núcleo e o núcleo à esquerda medem a liberdade no domínio e a redundância no contradomínio.
