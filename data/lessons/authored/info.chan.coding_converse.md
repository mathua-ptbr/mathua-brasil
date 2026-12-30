# Conversa do teorema da codificação de canal via desigualdade de Fano

A recíproca do teorema da codificação de canal com ruído mostra que nenhum código com taxa acima da capacidade pode atingir probabilidade de erro que tende a zero. A desigualdade de Fano relaciona o erro do decodificador à incerteza residual sobre a mensagem e transforma a capacidade em um limite superior inevitável para a taxa.

## Recíproca de Fano e limite superior da taxa

Considere um código de bloco de comprimento $n$ que transporta $M=2^{nR}$ mensagens equiprováveis por um canal discreto sem memória de capacidade $C$, e seja $P_e=\Pr(\hat W\ne W)$ a probabilidade de erro de bloco. A desigualdade de Fano fornece $H(W\mid Y^n)\le 1+P_e\log_2(M-1)\le 1+P_e nR$. Por outro lado, a capacidade do canal limita a informação transportada por $n$ usos:
$$I(W;Y^n)\le nC.$$
Combinando $\log_2 M=H(W)=I(W;Y^n)+H(W\mid Y^n)$ obtém-se
$$nR\le nC+1+P_e nR,\qquad R\le\frac{nC+1}{n(1-P_e)}=\frac{C+1/n}{1-P_e}.$$
Se $P_e\to 0$, então $\limsup R\le C$.

## Enunciados da recíproca fraca e da recíproca forte

A recíproca fraca afirma que, para qualquer sequência de códigos com taxas $R_n$ e probabilidades de erro de bloco $P_{e,n}$, se $P_{e,n}\to 0$, então $\limsup R_n\le C$. Reorganizando o limite de Fano obtém-se $R_n\le (C+1/n)/(1-P_{e,n})$, que tende a $C$ quando $P_{e,n}\to 0$. A recíproca forte é mais precisa: para qualquer $R>C$, a probabilidade de erro satisfaz $P_{e,n}\to 1$ quando $n\to\infty$, de modo que a comunicação confiável não é apenas impossível a taxas acima da capacidade, mas o decodificador falha quase sempre no limite. A recíproca se aplica a canais sem memória, em que a capacidade $C$ é a capacidade de letra única.

## Compromisso entre equivocação e erro

A desigualdade de Fano também limita a equivocação a posteriori sobre a mensagem por
$$H(W\mid Y^n)\le h_2(P_e)+P_e\log_2(M-1).$$
Para $P_e$ pequeno, isso é aproximadamente $h_2(P_e)+P_e nR$, que é pequeno quando $P_e$ é pequeno. Em $P_e=0$, o limite é zero, o que significa que o decodificador determina a mensagem exatamente. Em $P_e=1/2$ para mensagens binárias, ele é igual a um bit, a maior incerteza binária possível. Assim, a entropia residual e o erro de decodificação não podem ser ambos arbitrariamente grandes; um se troca pelo outro.

## Teorema

Para um código de bloco de comprimento $n$ com $M=2^{nR}$ mensagens equiprováveis por um canal discreto sem memória de capacidade $C$, a desigualdade de Fano fornece $H(W\mid Y^n)\le 1+P_e nR$ e o limite de capacidade fornece $I(W;Y^n)\le nC$. Como $\log_2 M=H(W)=I(W;Y^n)+H(W\mid Y^n)$,
$$nR\le nC+1+P_e nR,\qquad R\le\frac{nC+1}{n(1-P_e)}.$$
Fazendo $P_e\to0$ obtém-se $\limsup R\le C$, e em $P_e=0$ o decodificador determina a mensagem exatamente.

## Exemplo resolvido

Considere um canal com capacidade $C=2$ bits por uso, comprimento de bloco $n=5$ e probabilidade de erro de bloco $P_e=0.1$. O limite de Fano fornece
$$R\le\frac{5\cdot 2+1}{5(1-0.1)}=\frac{11}{4.5}=2.444444\text{ bits por uso}.$$
Para um código com $M=8$ mensagens e $P_e=1/8$, o limite de equivocação de Fano é
$$H(W\mid Y)\le h_2(1/8)+\tfrac18\log_2 7=0.543564+0.125(2.807355)=0.894483\text{ bits}.$$
Ambos os números decorrem diretamente da desigualdade de Fano e mostram que o comprimento de bloco finito acrescenta um termo de sobrecarga que desaparece a uma taxa $O(1/n)$.

## Contraexemplo

A recíproca de Fano não descarta códigos que atingem erro zero com comprimento de bloco finito abaixo da capacidade, nem implica $R\le C$ exatamente para $n$ finito. Para $P_e=0$, o limite é $R\le C+1/n$, o que permite um pequeno excesso positivo sobre $C$ em blocos curtos. O enunciado assintótico exige $n\to\infty$ e, para a forma limpa de letra única, canais em que $I(W;Y^n)\le nC$ vale com uma capacidade fixa por uso.

### Erro comum

Um erro comum é omitir o termo mais um na desigualdade de Fano e afirmar $R\le C$ para todo bloco finito. Outro erro é usar a recíproca forte para dizer que o erro é exatamente um em todo $n$ finito para $R>C$; trata-se de um enunciado de limite. Por fim, aplicar a recíproca de letra única a canais com memória ou realimentação exige uma capacidade definida com o condicionamento apropriado.

## Conceitos relacionados

Esta aula se baseia na desigualdade de Fano e na atingibilidade da codificação e leva à invariância sob realimentação, à separação fonte-canal e aos expoentes de erro.
