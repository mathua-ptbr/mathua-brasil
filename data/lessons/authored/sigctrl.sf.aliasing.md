# Aliasing espectral e filtros anti-aliasing

O aliasing é o dobramento do conteúdo espectral acima da frequência de Nyquist de volta para a banda observável após a amostragem. Frequências separadas por múltiplos inteiros da taxa de amostragem tornam-se indistinguíveis. Um filtro passa-baixa anti-aliasing antes do amostrador e uma banda de guarda de transição são as defesas padrão.

## Definição

Seja um tom contínuo de frequência $f_0\ge0$ amostrado a uma taxa $f_s>0$. Escreva o resto $r=f_0\bmod f_s$ em $[0,f_s)$. A frequência aparente na banda base $[0,f_s/2]$ é $f_{\mathrm{alias}}=r$ quando $r\le f_s/2$ e $f_{\mathrm{alias}}=f_s-r$ quando $r>f_s/2$. Equivalentemente, $f_{\mathrm{alias}}=|((f_0+f_s/2)\bmod f_s)-f_s/2|$. As frequências $f_0$ e $f_0+kf_s$ compartilham as mesmas amostras para todo inteiro $k$, e o mesmo ocorre com $f_s-f_0$ e $f_0$ para um cosseno real.

## Dobrando um único tom

Reduza a frequência de entrada módulo $f_s$ para obter $r$. Se $r$ estiver abaixo da frequência de Nyquist $f_s/2$, ele já é o alias. Se $r>f_s/2$, reflita-o em relação a $f_s/2$ para $f_s-r$. Para $f_0=1700$ Hz e $f_s=1000$ Hz, $r=700$ Hz excede 500 Hz, então o alias é $1000-700=300$ Hz.

## Taxas de amostragem ímpares e dobramento de meio bin

Quando $f_s$ é ímpar, a frequência de Nyquist é um meio-inteiro e um alias pode ser um não inteiro, como 3,00 Hz ou 5,50 Hz. A mesma regra de módulo e reflexão se aplica sem arredondamento: para $f_s=11$ Hz e $f_0=30$ Hz, $r=8$ Hz, que dobra para $11-8=3,00$ Hz. A fronteira de dobramento é um meio-inteiro, e um resto igual a $f_s/2$ ficaria exatamente sobre ela.

## Banda de guarda e frequência de corte anti-alias

Um amostrador ideal exigiria um filtro passa-baixa de ordem infinita com frequência de corte em $f_s/2$ e largura de transição nula. Filtros reais precisam de uma banda de transição entre a maior frequência da banda passante $f_{\max}$ e a banda de rejeição em $f_s-f_{\max}$. Reservar uma banda de guarda $g$ abaixo de $f_s/2$ limita a borda da banda passante a $f_s/2-g$, de modo que um amostrador de 48 kHz com uma banda de guarda de 4 kHz pode passar conteúdo apenas até 20 kHz.

## Dedução

Um tom real amostrado satisfaz $\cos(2\pi f_0(n/f_s))=\cos(2\pi r n/f_s)$ porque adicionar um múltiplo inteiro de $2\pi n$ à fase não altera o cosseno. Um cosseno também é par, então $\cos(2\pi r n/f_s)=\cos(2\pi(f_s-r)n/f_s)$ para $n$ inteiro. Essas duas identidades mostram que $r$ e $f_s-r$ produzem amostras idênticas. Escolher o representante em $[0,f_s/2]$ fornece a fórmula de dobramento enunciada; a banda de guarda segue imediatamente ao fixar o início da banda de rejeição em $f_s-f_{\max}$.

## Exemplo resolvido

Um tom de 1700 Hz amostrado a 1000 Hz tem resto 700 Hz e dobra para $1000-700=300$ Hz. Para $f_s=11$ Hz e $f_0=30$ Hz, o resto é $30\bmod11=8$ Hz, que dobra para $11-8=3,00$ Hz. Um amostrador de 48 kHz com uma banda de guarda de 4 kHz abaixo da frequência de Nyquist de 24 kHz passa frequências apenas até $24-4=20$ kHz.

## Contraexemplo

Amostrar um tom de 1000 Hz a $f_s=1000$ Hz dá $r=0$ e frequência de alias 0 Hz. A sequência amostrada é a constante $\cos(2\pi n)=1$ em cada amostra, então o registro digital parece um sinal DC e a oscilação desaparece. Isso demonstra que o aliasing pode colapsar um tom não nulo sobre a frequência zero quando o tom é um múltiplo inteiro da taxa de amostragem.

### Erro comum

O erro mais comum é parar após calcular $f_0\bmod f_s$ e esquecer de refletir os valores acima de $f_s/2$. Para 1700 Hz com amostragem de 1000 Hz, isso reportaria 700 Hz em vez do verdadeiro alias de 300 Hz. Outro erro é tentar remover o aliasing com um filtro passa-baixa digital após a amostragem; as componentes dobradas já coincidem com bins de baixa frequência válidos, então a filtragem antes do amostrador é necessária.

## Conceitos relacionados

Esta aula se baseia no teorema da amostragem de Nyquist-Shannon. Ela prepara Decimação, interpolação e reamostragem polifásica e Polos, zeros e resposta em frequência geométrica.
