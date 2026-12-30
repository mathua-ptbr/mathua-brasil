# O critério de Cauchy para séries

**Critério de Cauchy para séries:** uma série converge exatamente quando, a partir de certa posição, a soma de qualquer bloco de termos consecutivos posteriores pode ser tornada menor do que qualquer número positivo prescrito.

## O enunciado

Uma série converge exatamente quando, para todo épsilon positivo, existe uma posição N tal que a soma dos termos desde qualquer posição após N até qualquer posição posterior tem valor absoluto menor que épsilon. De modo equivalente, todo bloco de termos consecutivos da cauda é pequeno. Este é o critério de Cauchy aplicado à sequência das somas parciais, já que a soma de um bloco de termos é a diferença de duas somas parciais. Ele decide a convergência a partir dos próprios termos, sem nomear a soma.

## Por que isso importa

O critério é a ponte entre a convergência e o tamanho dos termos. Ele nunca menciona um candidato a limite, de modo que pode ser aplicado quando a soma é desconhecida, e é a ferramenta por trás dos testes da comparação e da razão. Nos reais, é também um enunciado de completude: as somas parciais convergem precisamente porque uma sequência de Cauchy nos reais converge. O mesmo critério caracteriza a convergência em qualquer espaço completo, e é por isso que ele reaparece ao longo de toda a análise.

## Resolvido: uma cauda geométrica

Para uma série geométrica de razão r de módulo menor que um, qualquer bloco de termos começando na posição m tem valor absoluto no máximo igual ao módulo do primeiro termo do bloco dividido por um menos o módulo de r. À medida que m cresce, o primeiro termo do bloco tende a zero, de modo que a cota do bloco pode ser tornada menor que qualquer épsilon. Este é o critério de Cauchy em ação para uma série já conhecida como convergente, e mostra como o resto de uma série geométrica é controlado pelo seu primeiro termo omitido.
